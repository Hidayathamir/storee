package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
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
	FindPage(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerID *int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	FindUsable(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerIDs []int64, userID int64, now time.Time, limit int) error
	FindRunning(ctx context.Context, db *gorm.DB, voucherList *entity.VoucherList, sellerID int64, now time.Time, limit int) error
	Redeem(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, now time.Time) error
	Release(ctx context.Context, db *gorm.DB, voucherID int64) error
	CountUserRedemptions(ctx context.Context, db *gorm.DB, count *int64, voucherID int64, userID int64) error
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
