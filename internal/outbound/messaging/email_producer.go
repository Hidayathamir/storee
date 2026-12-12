package messaging

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockProducerEmail.go -pkg=mock . EmailProducer

type EmailProducer interface {
	SendVerificationEmail(ctx context.Context, db *gorm.DB, event *dto.EmailVerificationEvent) error
}
