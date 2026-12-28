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

func (p *ProductChangedProducerImpl) SendProductChanged(ctx context.Context, db *gorm.DB, event *dto.ProductChangedEvent) error {
	// The reason the key is the product is because one consumer then rebuilds its search entry, one event at a time.
	err := p.send(ctx, db, topic.ProductChanged, event, strconv.FormatInt(event.ProductID, 10))
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ProductChangedProducerImpl).SendProductChanged")
	}
	return nil
}

func (p *ProductChangedProducerImpl) send(ctx context.Context, db *gorm.DB, topicName topic.Topic, event any, key string) error {
	if !p.Cfg.GetKafkaProducerEnabled() {
		logkit.Logger.WithContext(ctx).Warn("Kafka producer is disabled")
		return nil
	}

	value, err := json.Marshal(event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ProductChangedProducerImpl).send")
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
		return errkit.AddFuncName(err, "messaging.(*ProductChangedProducerImpl).send")
	}

	logkit.Logger.WithContext(ctx).WithField("topic", topicName.Primary).Debug("outbox record inserted")

	return nil
}
