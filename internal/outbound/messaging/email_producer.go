package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockProducerEmail.go -pkg=mock . EmailProducer

type EmailProducer interface {
	SendVerificationEmail(ctx context.Context, db *gorm.DB, event *dto.EmailVerificationEvent) error
	SendPasswordResetEmail(ctx context.Context, db *gorm.DB, event *dto.PasswordResetEvent) error
}

var _ EmailProducer = &EmailProducerImpl{}

type EmailProducerImpl struct {
	Cfg              *config.Config
	OutboxRepository repository.OutboxRepository
}

func NewEmailProducer(cfg *config.Config, outboxRepository repository.OutboxRepository) *EmailProducerImpl {
	return &EmailProducerImpl{
		Cfg:              cfg,
		OutboxRepository: outboxRepository,
	}
}
