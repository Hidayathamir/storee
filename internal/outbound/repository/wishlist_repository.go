package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

// The reason Create uses ON CONFLICT DO NOTHING is because a repeated wishlist add is a no-op for the same user and product, so the unique index absorbs the race instead of surfacing a conflict.
func (r *WishlistRepositoryImpl) Create(ctx context.Context, db *gorm.DB, item *entity.WishlistItem) error {
	result := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(item)
	if result.Error != nil {
		if isForeignKeyViolation(result.Error) {
			err := errkit.SetCode(result.Error, http.StatusNotFound)
			return errkit.AddFuncName(err, "repository.(*WishlistRepositoryImpl).Create")
		}
		return errkit.AddFuncName(result.Error, "repository.(*WishlistRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		existing := entity.WishlistItem{}
		if err := r.FindByUserIDAndProductID(ctx, db, &existing, item.UserID, item.ProductID); err != nil {
			return errkit.AddFuncName(err, "repository.(*WishlistRepositoryImpl).Create")
		}
		*item = existing
	}
	return nil
}

func (r *WishlistRepositoryImpl) DeleteByUserIDAndProductID(ctx context.Context, db *gorm.DB, userID int64, productID int64) (int64, error) {
	res := db.WithContext(ctx).
		Where(column.UserID.Eq(userID)).
		Where(column.ProductID.Eq(productID)).
		Delete(&entity.WishlistItem{})
	if res.Error != nil {
		return 0, errkit.AddFuncName(res.Error, "repository.(*WishlistRepositoryImpl).DeleteByUserIDAndProductID")
	}
	return res.RowsAffected, nil
}

func (r *WishlistRepositoryImpl) FindByUserIDAndProductID(ctx context.Context, db *gorm.DB, item *entity.WishlistItem, userID int64, productID int64) error {
	err := db.WithContext(ctx).
		Where(column.UserID.Eq(userID)).
		Where(column.ProductID.Eq(productID)).
		Take(item).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*WishlistRepositoryImpl).FindByUserIDAndProductID")
	}
	return nil
}

func (r *WishlistRepositoryImpl) FindPageByUserID(ctx context.Context, db *gorm.DB, itemList *entity.WishlistItemList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Model(&entity.WishlistItem{}).
		Where(column.UserID.Eq(userID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(itemList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*WishlistRepositoryImpl).FindPageByUserID")
	}
	return nil
}
