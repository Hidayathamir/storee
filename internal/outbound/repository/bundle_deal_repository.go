package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryBundleDeal.go -pkg=mock . BundleDealRepository

type BundleDealRepository interface {
	Create(ctx context.Context, db *gorm.DB, deal *entity.BundleDeal) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, deal *entity.BundleDeal, id int64, sellerID int64) error
	Update(ctx context.Context, db *gorm.DB, deal *entity.BundleDeal) error
	Delete(ctx context.Context, db *gorm.DB, id int64, sellerID int64) error
	FindBySellerID(ctx context.Context, db *gorm.DB, dealList *entity.BundleDealList, sellerID int64, limit int) error
	FindActive(ctx context.Context, db *gorm.DB, dealList *entity.BundleDealList, productIDs []int64, now time.Time) error
	FindOverlapping(ctx context.Context, db *gorm.DB, productIDs *[]int64, deal entity.BundleDeal) error
}

var _ BundleDealRepository = &BundleDealRepositoryImpl{}

type BundleDealRepositoryImpl struct {
	Cfg *config.Config
}

func NewBundleDealRepository(cfg *config.Config) *BundleDealRepositoryImpl {
	return &BundleDealRepositoryImpl{
		Cfg: cfg,
	}
}
