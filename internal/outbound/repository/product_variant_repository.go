package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryProductVariant.go -pkg=mock . ProductVariantRepository

type ProductVariantRepository interface {
	Create(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error
	Update(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error
	ReplaceOptions(ctx context.Context, db *gorm.DB, variantID int64, options []entity.ProductVariantOption) error
	Delete(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant) error
	FindByID(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error
	FindByProductID(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, productID int64) error
	FindMinPriceByProductID(ctx context.Context, db *gorm.DB, productID int64) (int64, bool, error)
	DecrementStock(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error
	IncrementStock(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error
	DeleteByProductID(ctx context.Context, db *gorm.DB, productID int64) error
}

var _ ProductVariantRepository = &ProductVariantRepositoryImpl{}

type ProductVariantRepositoryImpl struct {
	Cfg *config.Config
}

func NewProductVariantRepository(cfg *config.Config) *ProductVariantRepositoryImpl {
	return &ProductVariantRepositoryImpl{
		Cfg: cfg,
	}
}
