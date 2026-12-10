package messaging

import (
	"context"
	"encoding/json"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockProducerImage2.go -pkg=mock . ImageProducer

type ImageProducer interface {
	SendImageUploaded(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error
	SendImageLiked(ctx context.Context, db *gorm.DB, event *dto.ImageLikedEvent) error
	SendImageCommented(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error
	SendImageDeleted(ctx context.Context, db *gorm.DB, event *dto.ImageDeletedEvent) error
	SendMentionSync(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error
}

var _ ImageProducer = &ImageProducerImpl{}

type ImageProducerImpl struct {
	Cfg              *config.Config
	OutboxRepository repository.OutboxRepository
}

func NewImageProducer(cfg *config.Config, outboxRepository repository.OutboxRepository) *ImageProducerImpl {
	return &ImageProducerImpl{
		Cfg:              cfg,
		OutboxRepository: outboxRepository,
	}
}

func (p *ImageProducerImpl) SendImageUploaded(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
	err := p.send(ctx, db, topic.ImageUploaded, event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ImageProducerImpl).SendImageUploaded")
	}
	return nil
}

func (p *ImageProducerImpl) SendImageLiked(ctx context.Context, db *gorm.DB, event *dto.ImageLikedEvent) error {
	err := p.send(ctx, db, topic.ImageLiked, event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ImageProducerImpl).SendImageLiked")
	}
	return nil
}

func (p *ImageProducerImpl) SendImageCommented(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
	err := p.send(ctx, db, topic.ImageCommented, event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ImageProducerImpl).SendImageCommented")
	}
	return nil
}

func (p *ImageProducerImpl) SendImageDeleted(ctx context.Context, db *gorm.DB, event *dto.ImageDeletedEvent) error {
	err := p.send(ctx, db, topic.ImageDeleted, event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ImageProducerImpl).SendImageDeleted")
	}
	return nil
}

func (p *ImageProducerImpl) SendMentionSync(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
	err := p.send(ctx, db, topic.Mention, event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ImageProducerImpl).SendMentionSync")
	}
	return nil
}

func (p *ImageProducerImpl) send(ctx context.Context, db *gorm.DB, topicName topic.Topic, event any) error {
	if !p.Cfg.GetKafkaProducerEnabled() {
		logkit.Logger.WithContext(ctx).Warn("Kafka producer is disabled")
		return nil
	}

	value, err := json.Marshal(event)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ImageProducerImpl).send")
	}

	outbox := entity.Outbox{
		Topic:        topicName.Primary,
		Payload:      value,
		TraceContext: telemetry.InjectTraceContext(ctx),
		Status:       entity.OutboxStatusPending,
	}

	err = p.OutboxRepository.Insert(ctx, db, &outbox)
	if err != nil {
		return errkit.AddFuncName(err, "messaging.(*ImageProducerImpl).send")
	}

	logkit.Logger.WithContext(ctx).WithField("topic", topicName.Primary).Debug("outbox record inserted")

	return nil
}
