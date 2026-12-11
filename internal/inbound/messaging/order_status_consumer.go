package messaging

import (
	"context"
	"encoding/json"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/usecase/notificationusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/twmb/franz-go/pkg/kgo"
)

type OrderStatusConsumer struct {
	Usecase notificationusecase.NotificationUsecase
}

func NewOrderStatusConsumer(usecase notificationusecase.NotificationUsecase) *OrderStatusConsumer {
	return &OrderStatusConsumer{
		Usecase: usecase,
	}
}

func (c *OrderStatusConsumer) SendOrderStatus(ctx context.Context, record *kgo.Record) error {
	ctx, span := telemetry.StartConsumer(ctx, record)
	defer span.End()

	event := dto.OrderStatusEvent{}
	err := json.Unmarshal(record.Value, &event)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Error()
		return errkit.AddFuncName(errkit.WrapNonRetryable(err), "messaging.(*OrderStatusConsumer).SendOrderStatus")
	}

	err = c.Usecase.Record(ctx, event)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Error()
		return errkit.AddFuncName(err, "messaging.(*OrderStatusConsumer).SendOrderStatus")
	}

	return nil
}
