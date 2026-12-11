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
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newVariantRepoDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)

	return gormDB, mockDB
}

func TestProductVariantRepository_DecrementStock_GuardedUpdate(t *testing.T) {
	db, mockDB := newVariantRepoDB(t)
	repo := repository.NewProductVariantRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "product_variants" SET "stock"=stock - \$1,"updated_at"=\$2 WHERE id = \$3 AND stock > \$4 AND "product_variants"\."deleted_at" IS NULL`).
		WithArgs(int64(3), sqlmock.AnyArg(), int64(42), int64(2)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()

	err := repo.DecrementStock(context.Background(), db, 42, 3)

	require.NoError(t, err)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestProductVariantRepository_DecrementStock_NoRowsIsConflict(t *testing.T) {
	db, mockDB := newVariantRepoDB(t)
	repo := repository.NewProductVariantRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "product_variants" SET "stock"=stock - \$1,"updated_at"=\$2 WHERE id = \$3 AND stock > \$4 AND "product_variants"\."deleted_at" IS NULL`).
		WithArgs(int64(99), sqlmock.AnyArg(), int64(42), int64(98)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mockDB.ExpectCommit()

	err := repo.DecrementStock(context.Background(), db, 42, 99)

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestProductVariantRepository_DecrementStock_ZeroQuantityRejected(t *testing.T) {
	db, _ := newVariantRepoDB(t)
	repo := repository.NewProductVariantRepository(config.NewConfig())

	err := repo.DecrementStock(context.Background(), db, 42, 0)

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}
