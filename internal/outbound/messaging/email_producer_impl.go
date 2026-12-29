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

func (p *EmailProducerImpl) SendVerificationEmail(ctx context.Context, db *gorm.DB, event *dto.EmailVerificationEvent) error {
	// The reason the key is the recipient user is because all verification
	// events for one user then land on one partition, in order.
	err := p.send(ctx, db, topic.EmailVerification, event, strconv.FormatInt(event.UserID, 10))
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*EmailProducerImpl).SendVerificationEmail")
	}
	return nil
}

func (p *EmailProducerImpl) SendPasswordResetEmail(ctx context.Context, db *gorm.DB, event *dto.PasswordResetEvent) error {
	err := p.send(ctx, db, topic.EmailPasswordReset, event, strconv.FormatInt(event.UserID, 10))
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*EmailProducerImpl).SendPasswordResetEmail")
	}
	return nil
}

func (p *EmailProducerImpl) send(ctx context.Context, db *gorm.DB, topicName topic.Topic, event any, key string) error {
	if !p.Cfg.GetKafkaProducerEnabled() {
		logkit.Logger.WithContext(ctx).Warn("Kafka producer is disabled")
		return nil
	}

	value, err := json.Marshal(event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*EmailProducerImpl).send")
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
		return errkit.AddFuncName(err, "messaging.(*EmailProducerImpl).send")
	}

	logkit.Logger.WithContext(ctx).WithField("topic", topicName.Primary).Debug("outbox record inserted")

	return nil
}
