package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

func (r *BundleDealRepositoryImpl) Create(ctx context.Context, db *gorm.DB, deal *entity.BundleDeal) error {
	if err := db.WithContext(ctx).Create(deal).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*BundleDealRepositoryImpl).Create")
	}
	return nil
}

// Delete removes a deal of this seller. Orders keep the discount that they got.
func (r *BundleDealRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, id int64, sellerID int64) error {
	res := db.WithContext(ctx).Where(column.ID.Eq(id)).Where(column.SellerID.Eq(sellerID)).Delete(&entity.BundleDeal{})
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*BundleDealRepositoryImpl).Delete")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("bundle deal not found"), http.StatusNotFound), "bundle deal not found")
		return errkit.AddFuncName(err, "repository.(*BundleDealRepositoryImpl).Delete")
	}
	return nil
}

// FindBySellerID returns the newest deals of a seller.
func (r *BundleDealRepositoryImpl) FindBySellerID(ctx context.Context, db *gorm.DB, dealList *entity.BundleDealList, sellerID int64, limit int) error {
	err := db.WithContext(ctx).Preload("Products").Where(column.SellerID.Eq(sellerID)).
		Order(column.ID.Desc()).Limit(limit).Find(dealList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BundleDealRepositoryImpl).FindBySellerID")
	}
	return nil
}

// FindActive returns the deals that run now and have one of the products.
func (r *BundleDealRepositoryImpl) FindActive(ctx context.Context, db *gorm.DB, dealList *entity.BundleDealList, productIDs []int64, now time.Time) error {
	if len(productIDs) == 0 {
		return nil
	}
	err := db.WithContext(ctx).Preload("Products").
		Where(column.ID.InSubquery(dealsOf(db, productIDs))).
		Where(column.StartsAt.Lte(now)).
		Where(column.EndsAt.Gt(now)).
		Order(column.ID.Str()).Find(dealList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BundleDealRepositoryImpl).FindActive")
	}
	return nil
}

// FindOverlapping returns the products of the deal that another deal has in the same time.
func (r *BundleDealRepositoryImpl) FindOverlapping(ctx context.Context, db *gorm.DB, productIDs *[]int64, deal entity.BundleDeal) error {
	sameTime := db.Model(&entity.BundleDeal{}).Select(column.ID.Str()).
		Where(column.StartsAt.Lt(deal.EndsAt)).
		Where(column.EndsAt.Gt(deal.StartsAt))
	err := db.WithContext(ctx).Model(&entity.BundleDealProduct{}).
		Where(column.ProductID.In(deal.ProductIDs())).
		Where(column.DealID.InSubquery(sameTime)).
		Distinct().Pluck(column.ProductID.Str(), productIDs).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BundleDealRepositoryImpl).FindOverlapping")
	}
	return nil
}

func dealsOf(db *gorm.DB, productIDs []int64) *gorm.DB {
	return db.Model(&entity.BundleDealProduct{}).Select(column.DealID.Str()).Where(column.ProductID.In(productIDs))
}
