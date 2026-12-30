package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

func (r *VoucherRepositoryImpl) Create(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
	err := db.WithContext(ctx).Create(voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusConflict), "voucher code is taken")
		}
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).Create")
	}
	return nil
}

func (r *VoucherRepositoryImpl) Update(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
	err := db.WithContext(ctx).Save(voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusConflict), "voucher code is taken")
		}
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).Update")
	}
	return nil
}

func (r *VoucherRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
	err := db.WithContext(ctx).Delete(voucher).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).Delete")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindByID")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Where(column.ID.Eq(id)).Take(voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindByCodeForUpdate(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Where(column.Code.Eq(code)).Take(voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindByCodeForUpdate")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindByCode(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
	err := db.WithContext(ctx).Where(column.Code.Eq(code)).Take(voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindByCode")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerID *int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.Voucher).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if sellerID != nil {
		sellerQuery, sellerArg := column.SellerID.Eq(*sellerID)
		query = query.Where(sellerQuery, sellerArg)
	}
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(voucherList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindPage")
	}
	return nil
}

// FindUsable returns the vouchers of the platform and of the sellers that are not expired,
// not used up, and not used up by this buyer.
func (r *VoucherRepositoryImpl) FindUsable(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerIDs []int64, userID int64, now time.Time, limit int) error {
	voucherID := table.Voucher + "." + column.ID.Str()
	userQuery, userArg := column.UserID.Eq(userID)
	statusQuery, statusArg := column.Status.NotIn([]string{entity.OrderStatusCancelled})
	used := db.WithContext(ctx).Table(table.Order).
		Select("COUNT(DISTINCT "+column.CheckoutID.Str()+")").
		Where("("+column.VoucherID.Str()+" = "+voucherID+" OR "+column.ShippingVoucherID.Str()+" = "+voucherID+")").
		Where(userQuery, userArg).
		Where(statusQuery, statusArg)

	startQuery, startArg := column.StartsAt.Lte(now)
	expQuery, expArg := column.ExpiresAt.Gt(now)
	sellerQuery, sellerArg := column.SellerID.In(sellerIDs)
	err := db.WithContext(ctx).
		Where(startQuery, startArg).
		Where(expQuery, expArg).
		Where("("+column.UsageLimit.Str()+" = ? OR "+column.UsedCount.Str()+" < "+column.UsageLimit.Str()+")", 0).
		Where(db.Where(column.SellerID.IsNull()).Or(sellerQuery, sellerArg)).
		Where("("+column.PerUserLimit.Str()+" = ? OR (?) < "+column.PerUserLimit.Str()+")", 0, used).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit).
		Find(voucherList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindUsable")
	}
	return nil
}

// FindRunning returns the vouchers of a shop that work now, the first to end first.
func (r *VoucherRepositoryImpl) FindRunning(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerID int64, now time.Time, limit int) error {
	err := db.WithContext(ctx).
		Where(column.SellerID.Eq(sellerID)).
		Where(column.StartsAt.Lte(now)).
		Where(column.ExpiresAt.Gt(now)).
		Where("("+column.UsageLimit.Str()+" = ? OR "+column.UsedCount.Str()+" < "+column.UsageLimit.Str()+")", 0).
		Order(column.ExpiresAt.Str()).
		Order(column.ID.Str()).
		Limit(limit).
		Find(voucherList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindRunning")
	}
	return nil
}

func (r *VoucherRepositoryImpl) Redeem(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, now time.Time) error {
	idQuery, idArg := column.ID.Eq(voucher.ID)
	expQuery, expArg := column.ExpiresAt.Gt(now)
	res := db.WithContext(ctx).Model(&entity.Voucher{}).
		Where(idQuery, idArg).
		Where("("+column.UsageLimit.Str()+" = ? OR "+column.UsedCount.Str()+" < ?)", 0, voucher.UsageLimit).
		Where(expQuery, expArg).
		Update(column.UsedCount.Str(), gorm.Expr(column.UsedCount.Str()+" + 1"))
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*VoucherRepositoryImpl).Redeem")
	}
	if res.RowsAffected == 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("voucher no longer available"), http.StatusConflict), "voucher no longer available")
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).Redeem")
	}
	return nil
}

// Release returns one voucher redemption. The used_count>0 guard floors at
// zero, and a 0-row result (floor hit or soft-deleted row) is a no-op
// success: the order status flip under row lock is the exactly-once guard,
// so cancel must never strand on voucher state. Unscoped keeps the soft-
// deleted row reachable for decrement bookkeeping consistency.
func (r *VoucherRepositoryImpl) Release(ctx context.Context, db *gorm.DB, voucherID int64) error {
	idQuery, idArg := column.ID.Eq(voucherID)
	usedQuery, usedArg := column.UsedCount.Gt(0)
	res := db.WithContext(ctx).Unscoped().Model(&entity.Voucher{}).
		Where(idQuery, idArg).
		Where(usedQuery, usedArg).
		Update(column.UsedCount.Str(), gorm.Expr(column.UsedCount.Str()+" - 1"))
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*VoucherRepositoryImpl).Release")
	}
	return nil
}

// CountUserRedemptions counts the checkouts of one user that hold the voucher. A
// cancelled checkout gave its redemption back, so it does not count.
func (r *VoucherRepositoryImpl) CountUserRedemptions(ctx context.Context, db *gorm.DB, count *int64, voucherID int64, userID int64) error {
	voucherQuery, voucherArg := column.VoucherID.Eq(voucherID)
	shippingQuery, shippingArg := column.ShippingVoucherID.Eq(voucherID)
	userQuery, userArg := column.UserID.Eq(userID)
	statusQuery, statusArg := column.Status.NotIn([]string{entity.OrderStatusCancelled})
	err := db.WithContext(ctx).Table(table.Order).
		Where(db.Where(voucherQuery, voucherArg).Or(shippingQuery, shippingArg)).
		Where(userQuery, userArg).
		Where(statusQuery, statusArg).
		Distinct(column.CheckoutID.Str()).
		Count(count).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).CountUserRedemptions")
	}
	return nil
}
