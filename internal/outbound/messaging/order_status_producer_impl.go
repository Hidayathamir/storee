package messaging

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"gorm.io/gorm"
)

func (p *OrderStatusProducerImpl) SendOrderStatus(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
	// The reason the key is the order is because all status events for one
	// order then land on one partition, in order.
	err := p.send(ctx, db, topic.OrderStatus, event, strconv.FormatInt(event.OrderID, 10))
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*OrderStatusProducerImpl).SendOrderStatus")
	}
	return nil
}

func (p *OrderStatusProducerImpl) send(ctx context.Context, db *gorm.DB, topicName topic.Topic, event any, key string) error {
	if !p.Cfg.GetKafkaProducerEnabled() {
		logkit.Logger.WithContext(ctx).Warn("Kafka producer is disabled")
		return nil
	}

	value, err := json.Marshal(event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*OrderStatusProducerImpl).send")
	}

	outbox := entity.Outbox{
		Topic:        topicName.Primary,
		Key:          key,
		Payload:      value,
		TraceContext: telemetry.InjectTraceContext(ctx),
		Status:       entity.OutboxStatusPending,
	}

	err = p.OutboxRepository.Insert(ctx, db, &outbox)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*OrderStatusProducerImpl).send")
	}

	logkit.Logger.WithContext(ctx).WithField("topic", topicName.Primary).Debug("outbox record inserted")

	return nil
}
