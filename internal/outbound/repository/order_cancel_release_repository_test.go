package repository_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
)

func TestProductVariantRepository_IncrementStock_GuardedUpdate(t *testing.T) {
	db, mockDB := newVariantRepoDB(t)
	repo := repository.NewProductVariantRepository(config.NewConfig())
	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "product_variants" SET "stock"=stock \+ \$1,"updated_at"=\$2 WHERE id = \$3`).
		WithArgs(int64(3), sqlmock.AnyArg(), int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()
	require.NoError(t, repo.IncrementStock(context.Background(), db, 42, 3))
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestProductVariantRepository_IncrementStock_ZeroRowsConflict(t *testing.T) {
	db, mockDB := newVariantRepoDB(t)
	repo := repository.NewProductVariantRepository(config.NewConfig())
	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "product_variants" SET "stock"=stock \+ \$1`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mockDB.ExpectCommit()
	err := repo.IncrementStock(context.Background(), db, 42, 3)
	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductVariantRepository_IncrementStock_ZeroQuantityRejected(t *testing.T) {
	db, _ := newVariantRepoDB(t)
	repo := repository.NewProductVariantRepository(config.NewConfig())
	err := repo.IncrementStock(context.Background(), db, 42, 0)
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestVoucherRepository_Release_GuardedUpdate(t *testing.T) {
	db, mockDB := newPromoRepoDB(t)
	repo := repository.NewVoucherRepository(config.NewConfig())
	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "vouchers" SET "used_count"=used_count - 1,"updated_at"=\$1 WHERE id = \$2 AND used_count > \$3`).
		WithArgs(sqlmock.AnyArg(), int64(11), int64(0)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()
	require.NoError(t, repo.Release(context.Background(), db, 11))
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestVoucherRepository_Release_ZeroRowsIsNoOp(t *testing.T) {
	db, mockDB := newPromoRepoDB(t)
	repo := repository.NewVoucherRepository(config.NewConfig())
	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "vouchers" SET "used_count"=used_count - 1`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mockDB.ExpectCommit()
	// The reason a guard floor hit (or soft-deleted row) is a no-op success
	// is because a cancel must never strand on voucher state; the order
	// row-lock plus status flip is the exactly-once guard, not this counter.
	require.NoError(t, repo.Release(context.Background(), db, 11))
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestFlashSaleRepository_ReleaseFlash_GuardedUpdate(t *testing.T) {
	db, mockDB := newPromoRepoDB(t)
	repo := repository.NewFlashSaleRepository(config.NewConfig())
	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "flash_sale_variants" SET "flash_used"=flash_used - \$1,"updated_at"=\$2 WHERE id = \$3 AND flash_used >= \$4`).
		WithArgs(int64(2), sqlmock.AnyArg(), int64(9), int64(2)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()
	require.NoError(t, repo.ReleaseFlash(context.Background(), db, 9, 2))
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestFlashSaleRepository_ReleaseFlash_ZeroRowsConflict(t *testing.T) {
	db, mockDB := newPromoRepoDB(t)
	repo := repository.NewFlashSaleRepository(config.NewConfig())
	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "flash_sale_variants" SET "flash_used"=flash_used - \$1`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mockDB.ExpectCommit()
	err := repo.ReleaseFlash(context.Background(), db, 9, 2)
	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestFlashSaleRepository_ReleaseFlash_ZeroQuantityRejected(t *testing.T) {
	db, _ := newPromoRepoDB(t)
	repo := repository.NewFlashSaleRepository(config.NewConfig())
	err := repo.ReleaseFlash(context.Background(), db, 9, 0)
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}
