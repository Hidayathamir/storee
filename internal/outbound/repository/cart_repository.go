package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryCart.go -pkg=mock . CartRepository

type CartRepository interface {
	FindOrCreateByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error
	FindByUserID(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error
	FindItemByID(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error
	FindItemByCartAndVariant(ctx context.Context, db *gorm.DB, item *entity.CartItem, cartID int64, variantID int64) error
	UpsertItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error
	UpdateItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error
	DeleteItem(ctx context.Context, db *gorm.DB, item *entity.CartItem) error
	FindItemsByCartID(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList, cartID int64) error
	AttachLiveData(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error
	FindByUserIDForUpdate(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error
	ClearItemsByCartID(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error
}

var _ CartRepository = &CartRepositoryImpl{}

type CartRepositoryImpl struct {
	Cfg *config.Config
}

func NewCartRepository(cfg *config.Config) *CartRepositoryImpl {
	return &CartRepositoryImpl{
		Cfg: cfg,
	}
}
