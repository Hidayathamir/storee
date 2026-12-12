package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryPayment.go -pkg=mock . PaymentRepository

// The reason there is no plain FindByID is because every payment read either locks the row for a state flip or looks up the pending payment by order, so an unlocked read would only serve stale snapshots.
type PaymentRepository interface {
	Create(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, payment *entity.Payment, id int64) error
	FindPendingByOrderID(ctx context.Context, db *gorm.DB, payment *entity.Payment, orderID int64) error
	MarkPaid(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
	MarkFailed(ctx context.Context, db *gorm.DB, payment *entity.Payment) error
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
