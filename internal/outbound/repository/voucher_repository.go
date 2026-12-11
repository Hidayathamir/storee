package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryVoucher.go -pkg=mock . VoucherRepository

type VoucherRepository interface {
	Create(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error
	Update(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error
	Delete(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error
	FindByID(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error
	FindByCodeForUpdate(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error
	FindByCode(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error
	FindPage(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, cursor pagination.Cursor, hasCursor bool, limit int) error
	Redeem(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, now time.Time) error
}

var _ VoucherRepository = &VoucherRepositoryImpl{}

type VoucherRepositoryImpl struct {
	Cfg *config.Config
}

func NewVoucherRepository(cfg *config.Config) *VoucherRepositoryImpl {
	return &VoucherRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *VoucherRepositoryImpl) Create(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
	err := db.WithContext(ctx).Create(voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).Create")
	}
	return nil
}

func (r *VoucherRepositoryImpl) Update(ctx context.Context, db *gorm.DB, voucher *entity.Voucher) error {
	err := db.WithContext(ctx).Save(voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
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
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindByID")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Where(column.ID.Eq(id)).Take(voucher).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindByCodeForUpdate(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).Where(column.Code.Eq(code)).Take(voucher).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindByCodeForUpdate")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindByCode(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
	err := db.WithContext(ctx).Where(column.Code.Eq(code)).Take(voucher).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*VoucherRepositoryImpl).FindByCode")
	}
	return nil
}

func (r *VoucherRepositoryImpl) FindPage(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.Voucher).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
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

// The reason Redeem is one guarded UPDATE is because a read-then-write on the
// usage counter lets two checkouts spend the last slot twice, so the
// usage_limit predicate makes the check atomic on the locked row.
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
