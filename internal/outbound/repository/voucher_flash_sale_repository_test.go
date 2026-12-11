package repository_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newPromoRepoDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)

	return gormDB, mockDB
}

func TestVoucherRepository_Redeem_GuardedUpdate(t *testing.T) {
	db, mockDB := newPromoRepoDB(t)
	repo := repository.NewVoucherRepository(config.NewConfig())
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	voucher := &entity.Voucher{ID: 11, UsageLimit: 100, UsedCount: 3}

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "vouchers" SET "used_count"=used_count \+ 1,"updated_at"=\$1 WHERE id = \$2 AND \(\(usage_limit = \$3 OR used_count < \$4\)\) AND expires_at > \$5 AND "vouchers"\."deleted_at" IS NULL`).
		WithArgs(sqlmock.AnyArg(), int64(11), int64(0), int64(100), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()

	err := repo.Redeem(context.Background(), db, voucher, now)

	require.NoError(t, err)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestVoucherRepository_Redeem_NoRows_Conflict(t *testing.T) {
	db, mockDB := newPromoRepoDB(t)
	repo := repository.NewVoucherRepository(config.NewConfig())
	now := time.Now()
	voucher := &entity.Voucher{ID: 11, UsageLimit: 5, UsedCount: 5}

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "vouchers" SET "used_count"=used_count \+ 1`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mockDB.ExpectCommit()

	err := repo.Redeem(context.Background(), db, voucher, now)

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestFlashSaleRepository_RedeemFlash_GuardedUpdate(t *testing.T) {
	db, mockDB := newPromoRepoDB(t)
	repo := repository.NewFlashSaleRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "flash_sale_variants" SET "flash_used"=flash_used \+ \$1,"updated_at"=\$2 WHERE id = \$3 AND flash_stock - flash_used >= \$4`).
		WithArgs(int64(2), sqlmock.AnyArg(), int64(9), int64(2)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()

	err := repo.RedeemFlash(context.Background(), db, 9, 2)

	require.NoError(t, err)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestFlashSaleRepository_RedeemFlash_NoRows_Conflict(t *testing.T) {
	db, mockDB := newPromoRepoDB(t)
	repo := repository.NewFlashSaleRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "flash_sale_variants" SET "flash_used"=flash_used \+ \$1`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mockDB.ExpectCommit()

	err := repo.RedeemFlash(context.Background(), db, 9, 2)

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}
