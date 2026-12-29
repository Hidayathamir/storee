package main

import (
	"context"
	"sync"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/internal/usecase/orderusecase"
	"github.com/Hidayathamir/storee/internal/usecase/shipmentusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/shutdown"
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

	var productRepo repository.ProductRepository
	productRepo = repository.NewProductRepository(cfg)
	productRepo = repository.NewProductRepositoryMwLogger(productRepo)

	var orderUsecase orderusecase.OrderUsecase
	// The reason the Cart and Address repos are nil is because only Create, GetByID and List use them, and the sweep calls none of these.
	orderUsecase = orderusecase.NewOrderUsecase(cfg, db, orderRepo, nil, nil, variantRepo, productRepo, voucherRepo, flashRepo, nil, paymentRepo, orderStatusProducer, productChangedProducer)
	orderUsecase = orderusecase.NewOrderUsecaseMwLogger(orderUsecase)

	var shipmentRepo repository.ShipmentRepository
	shipmentRepo = repository.NewShipmentRepository(cfg)
	shipmentRepo = repository.NewShipmentRepositoryMwLogger(shipmentRepo)

	var shipmentUsecase shipmentusecase.ShipmentUsecase
	shipmentUsecase = shipmentusecase.NewShipmentUsecase(cfg, db, shipmentRepo, orderRepo, productRepo, orderStatusProducer, productChangedProducer)
	shipmentUsecase = shipmentusecase.NewShipmentUsecaseMwLogger(shipmentUsecase)

	stopTraceProvider := telemetry.InitTraceProvider(cfg)
	defer stopTraceProvider()

	stopLogProvider := telemetry.InitLogProvider(cfg)
	defer stopLogProvider()

	ctx, cancel := shutdown.Signal()
	defer cancel()
	runExpirySweep(ctx, cfg, []step{
		{"unpaid orders cancelled", orderUsecase.ExpirePending},
		{"orders of banned sellers refunded", orderUsecase.CancelOfBannedSellers},
		{"unshipped orders refunded", orderUsecase.CancelUnshipped},
		{"parcels moved", shipmentUsecase.MoveParcels},
		{"shipped orders completed", shipmentUsecase.CompleteDue},
		{"returns of banned sellers disputed", shipmentUsecase.DisputeOfBannedSellers},
		{"unanswered returns refunded", shipmentUsecase.RefundDue},
	}, shutdown.Drain)
}

// step ends one kind of overdue order. Run returns how many orders it found and
// changed, and the ids that failed.
type step struct {
	name string
	run  func(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error)
}

// runExpirySweep runs all steps on each tick. The first sweep runs immediately so a restart does not strand
// already-expired orders for a full interval; each tick drains up to
// expiry_max_batches batches before waiting. Duplicate ticks across
// replicas are safe: the row lock + status flip make each step exactly-once.
func runExpirySweep(ctx context.Context, cfg *config.Config, steps []step, budget time.Duration) {
	wg := &sync.WaitGroup{}

	logkit.Logger.Info("starting order expiry worker")

	interval := time.Duration(cfg.GetOrderExpiryPollIntervalSeconds()) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	wg.Add(1)
	go func() {
		defer wg.Done()
		sweep := func(trigger string) {
			// The reason each step has its own limit and error is because one failing kind of order must not stop the others.
			for _, st := range steps {
				runStep(ctx, cfg, st, trigger)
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

	<-ctx.Done()
	logkit.Logger.Info("got a stop signal, shutting down order expiry worker")
	if !shutdown.Wait(wg, budget) {
		logkit.Logger.Warn("order expiry worker did not finish in time, unfinished work is left for the next start")
		return
	}

	logkit.Logger.Info("end process of order expiry worker")
}

func runStep(ctx context.Context, cfg *config.Config, st step, trigger string) {
	limit := cfg.GetOrderExpiryBatchSize()
	// The reason failed ids are excluded from later batches of THIS tick is
	// because a full head of poisons would otherwise starve later due orders;
	// the set resets next tick, so poisons get one retry per interval.
	var failed []int64
	for batch := 0; batch < cfg.GetOrderExpiryMaxBatches() && ctx.Err() == nil; batch++ {
		scanned, done, failedIDs, err := st.run(ctx, time.Now(), limit, failed)
		if err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithField("step", st.name).WithField("trigger", trigger).
				Error("order expiry sweep failed")
			return
		}
		failed = append(failed, failedIDs...)
		if done > 0 {
			logkit.Logger.WithContext(ctx).WithField("done", done).
				WithField("scanned", scanned).
				WithField("failed", len(failed)).
				WithField("trigger", trigger).Info(st.name)
		}
		if scanned < limit {
			return
		}
	}
}
