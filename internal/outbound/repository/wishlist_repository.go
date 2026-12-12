package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryWishlist.go -pkg=mock . WishlistRepository

type WishlistRepository interface {
	Create(ctx context.Context, db *gorm.DB, item *entity.WishlistItem) error
	DeleteByUserIDAndProductID(ctx context.Context, db *gorm.DB, userID int64, productID int64) (int64, error)
	FindByUserIDAndProductID(ctx context.Context, db *gorm.DB, item *entity.WishlistItem, userID int64, productID int64) error
	FindPageByUserID(ctx context.Context, db *gorm.DB, itemList *entity.WishlistItemList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
}

var _ WishlistRepository = &WishlistRepositoryImpl{}

type WishlistRepositoryImpl struct {
	Cfg *config.Config
}

func NewWishlistRepository(cfg *config.Config) *WishlistRepositoryImpl {
	return &WishlistRepositoryImpl{
		Cfg: cfg,
	}
}
