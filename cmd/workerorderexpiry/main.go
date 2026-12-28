package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/internal/usecase/orderusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func main() {
	cfg := config.NewConfig()

	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)

	var orderRepo repository.OrderRepository
	orderRepo = repository.NewOrderRepository(cfg)
	orderRepo = repository.NewOrderRepositoryMwLogger(orderRepo)

	var variantRepo repository.ProductVariantRepository
	variantRepo = repository.NewProductVariantRepository(cfg)
	variantRepo = repository.NewProductVariantRepositoryMwLogger(variantRepo)

	var voucherRepo repository.VoucherRepository
	voucherRepo = repository.NewVoucherRepository(cfg)
	voucherRepo = repository.NewVoucherRepositoryMwLogger(voucherRepo)

	var flashRepo repository.FlashSaleRepository
	flashRepo = repository.NewFlashSaleRepository(cfg)
	flashRepo = repository.NewFlashSaleRepositoryMwLogger(flashRepo)

	var paymentRepo repository.PaymentRepository
	paymentRepo = repository.NewPaymentRepository(cfg)
	paymentRepo = repository.NewPaymentRepositoryMwLogger(paymentRepo)

	var outboxRepo repository.OutboxRepository
	outboxRepo = repository.NewOutboxRepository(cfg)
	outboxRepo = repository.NewOutboxRepositoryMwLogger(outboxRepo)

	var orderStatusProducer messaging.OrderStatusProducer
	orderStatusProducer = messaging.NewOrderStatusProducer(cfg, outboxRepo)
	orderStatusProducer = messaging.NewOrderStatusProducerMwLogger(orderStatusProducer)

	var productChangedProducer messaging.ProductChangedProducer
	productChangedProducer = messaging.NewProductChangedProducer(cfg, outboxRepo)
	productChangedProducer = messaging.NewProductChangedProducerMwLogger(productChangedProducer)

	var orderUsecase orderusecase.OrderUsecase
	// The reason the Cart/Address/Product repos are nil is because
	// ExpirePending/cancelOrderTx never reach them (Create/GetByID/List do,
	// and the sweep never calls those); wiring them here would be dead
	// weight. Keeping the invariant explicit guards against a future sweep
	// path silently needing a repo that was never wired.
	orderUsecase = orderusecase.NewOrderUsecase(cfg, db, orderRepo, nil, nil, variantRepo, nil, voucherRepo, flashRepo, paymentRepo, orderStatusProducer, productChangedProducer)
	orderUsecase = orderusecase.NewOrderUsecaseMwLogger(orderUsecase)

	stopTraceProvider := telemetry.InitTraceProvider(cfg)
	defer stopTraceProvider()

	stopLogProvider := telemetry.InitLogProvider(cfg)
	defer stopLogProvider()

	runExpirySweep(cfg, orderUsecase)
}

// runExpirySweep ticks the shared cancel core over due pending_payment
// orders. The first sweep runs immediately so a restart does not strand
// already-expired orders for a full interval; each tick drains up to
// expiry_max_batches batches before waiting. Duplicate ticks across
// replicas are safe: the row lock + status flip make cancels exactly-once.
func runExpirySweep(cfg *config.Config, usecase orderusecase.OrderUsecase) {
	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}

	logkit.Logger.Info("starting order expiry worker")

	interval := time.Duration(cfg.GetOrderExpiryPollIntervalSeconds()) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	wg.Add(1)
	go func() {
		defer wg.Done()
		sweep := func(trigger string) {
			limit := cfg.GetOrderExpiryBatchSize()
			// The reason failed ids are excluded from later batches of THIS
			// tick is because a full head of poisons would otherwise starve
			// later due orders; the set resets next tick, so poisons get one
			// retry per interval.
			var failed []int64
			for batch := 0; batch < cfg.GetOrderExpiryMaxBatches(); batch++ {
				scanned, cancelled, failedIDs, err := usecase.ExpirePending(ctx, time.Now(), limit, failed)
				if err != nil {
					logkit.Logger.WithContext(ctx).WithError(err).WithField("trigger", trigger).
						Error("order expiry sweep failed")
					return
				}
				failed = append(failed, failedIDs...)
				if cancelled > 0 {
					logkit.Logger.WithContext(ctx).WithField("cancelled", cancelled).
						WithField("scanned", scanned).
						WithField("failed", len(failed)).
						WithField("trigger", trigger).Info("expired orders cancelled")
				}
				if scanned < limit {
					return
				}
			}
		}
		sweep("startup")
		for {
			select {
			case <-ticker.C:
				sweep("tick")
			case <-ctx.Done():
				return
			}
		}
	}()

	terminateSignals := make(chan os.Signal, 1)
	signal.Notify(terminateSignals, syscall.SIGINT, syscall.SIGTERM)

	s := <-terminateSignals
	logkit.Logger.Info("Got one of stop signals, shutting down order expiry worker, SIGNAL NAME :", s)

	logkit.Logger.Info("canceling")
	cancel()
	logkit.Logger.Info("canceled")

	logkit.Logger.Info("wait for all expiry cycles to finish")
	wg.Wait()
	logkit.Logger.Info("done waiting")

	logkit.Logger.Info("end process of order expiry worker")
}
