package route

import (
	"context"
	"sync"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dependency_injection"
	"github.com/Hidayathamir/storee/internal/inbound/messaging"
	"github.com/Hidayathamir/storee/pkg/constant/consumergroup"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/twmb/franz-go/pkg/kgo"
)

func Setup(ctx context.Context, cfg *config.Config, producer *kgo.Client, consumers *dependency_injection.Consumers, usecases *dependency_injection.Usecases, wg *sync.WaitGroup) {
	// The reason --- primary consumers: single ---

	wg.Go(func() {
		consumerGroup := consumergroup.EmailVerificationSend
		_topic := topic.EmailVerification
		handler := messaging.IdempotencyHandlerSingle(usecases.IdempotencyUsecase, consumerGroup, consumers.EmailConsumer.SendVerificationEmail)
		messaging.ConsumeEventSingle(ctx, cfg, producer, consumerGroup, _topic, handler)
	})

	// The reason --- retry consumers: single handlers ---

	wg.Go(func() {
		consumerGroup := consumergroup.EmailVerificationSendRetry
		_topic := topic.EmailVerification
		handler := messaging.IdempotencyHandlerSingle(usecases.IdempotencyUsecase, consumerGroup, consumers.EmailConsumer.SendVerificationEmail)
		messaging.ConsumeEventRetry(ctx, cfg, producer, consumerGroup, _topic, handler)
	})

	wg.Go(func() {
		consumerGroup := consumergroup.OrderStatusSend
		_topic := topic.OrderStatus
		handler := messaging.IdempotencyHandlerSingle(usecases.IdempotencyUsecase, consumerGroup, consumers.OrderStatusConsumer.SendOrderStatus)
		messaging.ConsumeEventSingle(ctx, cfg, producer, consumerGroup, _topic, handler)
	})

	wg.Go(func() {
		consumerGroup := consumergroup.OrderStatusSendRetry
		_topic := topic.OrderStatus
		handler := messaging.IdempotencyHandlerSingle(usecases.IdempotencyUsecase, consumerGroup, consumers.OrderStatusConsumer.SendOrderStatus)
		messaging.ConsumeEventRetry(ctx, cfg, producer, consumerGroup, _topic, handler)
	})
}
