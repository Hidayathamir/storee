package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryPayout.go -pkg=mock . PayoutRepository

type PayoutRepository interface {
	Create(ctx context.Context, db *gorm.DB, payout *entity.Payout) error
	FindByRequestID(ctx context.Context, db *gorm.DB, payoutList *entity.PayoutList, sellerID int64, requestID string) error
	FindByIDAndSellerID(ctx context.Context, db *gorm.DB, payout *entity.Payout, id int64, sellerID int64) error
	FindPageBySellerID(ctx context.Context, db *gorm.DB, payoutList *entity.PayoutList, sellerID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	SumBySellerID(ctx context.Context, db *gorm.DB, sellerID int64) (int64, error)
}

var _ PayoutRepository = &PayoutRepositoryImpl{}

type PayoutRepositoryImpl struct {
	Config *config.Config
}

func NewPayoutRepository(cfg *config.Config) *PayoutRepositoryImpl {
	return &PayoutRepositoryImpl{Config: cfg}
}
