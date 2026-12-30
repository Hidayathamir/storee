package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

func (r *PayoutRepositoryImpl) Create(ctx context.Context, db *gorm.DB, payout *entity.Payout) error {
	if err := db.WithContext(ctx).Create(payout).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*PayoutRepositoryImpl).Create")
	}
	return nil
}

// FindByRequestID gives an empty list when the request made no payout.
func (r *PayoutRepositoryImpl) FindByRequestID(ctx context.Context, db *gorm.DB, payoutList *entity.PayoutList, sellerID int64, requestID string) error {
	err := db.WithContext(ctx).
		Where(column.SellerID.Eq(sellerID)).
		Where(column.RequestID.Eq(requestID)).
		Find(payoutList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*PayoutRepositoryImpl).FindByRequestID")
	}
	return nil
}

func (r *PayoutRepositoryImpl) FindByIDAndSellerID(ctx context.Context, db *gorm.DB, payout *entity.Payout, id int64, sellerID int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Where(column.SellerID.Eq(sellerID)).Take(payout).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusNotFound), "payout not found")
		}
		return errkit.AddFuncName(err, "repository.(*PayoutRepositoryImpl).FindByIDAndSellerID")
	}
	return nil
}

// FindPageBySellerID returns the payouts of the seller, newest first.
func (r *PayoutRepositoryImpl) FindPageBySellerID(ctx context.Context, db *gorm.DB, payoutList *entity.PayoutList, sellerID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).
		Where(column.SellerID.Eq(sellerID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	if err := query.Find(payoutList).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*PayoutRepositoryImpl).FindPageBySellerID")
	}
	return nil
}

func (r *PayoutRepositoryImpl) SumBySellerID(ctx context.Context, db *gorm.DB, sellerID int64) (int64, error) {
	var sum int64
	err := db.WithContext(ctx).Model(&entity.Payout{}).
		Where(column.SellerID.Eq(sellerID)).
		Select("coalesce(sum(" + column.Amount.Str() + "), 0)::bigint").
		Scan(&sum).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*PayoutRepositoryImpl).SumBySellerID")
	}
	return sum, nil
}
