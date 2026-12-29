package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryPayment.go -pkg=mock . PaymentRepository

type PaymentRepository interface {
	Create(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, payment *entity.Payment, id int64) error
	FindPendingByCheckoutID(ctx context.Context, db *gorm.DB, payment *entity.Payment, checkoutID int64) error
	MarkPaid(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
	MarkRefunded(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
}

var _ PaymentRepository = &PaymentRepositoryImpl{}

type PaymentRepositoryImpl struct {
	Cfg *config.Config
}

func NewPaymentRepository(cfg *config.Config) *PaymentRepositoryImpl {
	return &PaymentRepositoryImpl{
		Cfg: cfg,
	}
}
