package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryProduct.go -pkg=mock . ProductRepository

type ProductRepository interface {
	Create(ctx context.Context, db *gorm.DB, product *entity.Product) error
	Update(ctx context.Context, db *gorm.DB, product *entity.Product) error
	Delete(ctx context.Context, db *gorm.DB, product *entity.Product) error
	FindByID(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error
	FindPage(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error
	ReplaceImages(ctx context.Context, db *gorm.DB, productID int64, images []entity.ProductImage) error
	DeleteImageByID(ctx context.Context, db *gorm.DB, imageID int64, productID int64) error
	DeleteImageByURL(ctx context.Context, db *gorm.DB, imageURL string, productID int64) error
	IsImageKeyUsed(ctx context.Context, db *gorm.DB, used *bool, key string) error
	AttachMinPrices(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error
	FindByIDs(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error
	AttachSellers(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error
	ChangeStatusOfSeller(ctx context.Context, db *gorm.DB, ids *[]int64, sellerID int64, from string, to string) error
	LockSeller(ctx context.Context, db *gorm.DB, banned *bool, sellerID int64) error
	SetStatus(ctx context.Context, db *gorm.DB, productID int64, status string, removedReason string) error
	AddSold(ctx context.Context, db *gorm.DB, productID int64, quantity int64) error
	CountBySellerID(ctx context.Context, db *gorm.DB, sellerID int64) (int64, error)
}

var _ ProductRepository = &ProductRepositoryImpl{}

type ProductRepositoryImpl struct {
	Cfg *config.Config
}

func NewProductRepository(cfg *config.Config) *ProductRepositoryImpl {
	return &ProductRepositoryImpl{
		Cfg: cfg,
	}
}
