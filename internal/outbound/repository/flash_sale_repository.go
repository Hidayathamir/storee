package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlashSale.go -pkg=mock . FlashSaleRepository

type FlashSaleRepository interface {
	Create(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error
	Update(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error
	Delete(ctx context.Context, db *gorm.DB, sale *entity.FlashSale) error
	FindByID(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, sale *entity.FlashSale, id int64) error
	FindPage(ctx context.Context, db *gorm.DB, saleList *entity.FlashSaleList, sellerID *int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	FindOverlapping(ctx context.Context, db *gorm.DB, variantIDs *[]int64, sale entity.FlashSale) error
	RedeemFlash(ctx context.Context, db *gorm.DB, linkID int64, quantity int64) error
	ReleaseFlash(ctx context.Context, db *gorm.DB, linkID int64, quantity int64) error
	AttachActiveForVariants(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error
	AttachActiveForProducts(ctx context.Context, db *gorm.DB, productList *entity.ProductList, now time.Time) error
	AttachActiveForVariantsForUpdate(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error
	FindActiveByVariantIDForUpdate(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, variantID int64, now time.Time) error
}

var _ FlashSaleRepository = &FlashSaleRepositoryImpl{}

type FlashSaleRepositoryImpl struct {
	Cfg *config.Config
}

func NewFlashSaleRepository(cfg *config.Config) *FlashSaleRepositoryImpl {
	return &FlashSaleRepositoryImpl{
		Cfg: cfg,
	}
}
