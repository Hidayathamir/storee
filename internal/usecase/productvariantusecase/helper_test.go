package productvariantusecase_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productvariantusecase"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newFakeDB(t *testing.T) (gormDB *gorm.DB, sqlMockDB sqlmock.Sqlmock) {
	t.Helper()

	var sqlDB *sql.DB
	var err error

	sqlDB, sqlMockDB, err = sqlmock.New()
	require.NoError(t, err)

	gormDB, err = gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, sqlMockDB
}

type variantFakes struct {
	Usecase *productvariantusecase.ProductVariantUsecaseImpl
	Variant *mock.ProductVariantRepositoryMock
	Product *mock.ProductRepositoryMock
	DB      sqlmock.Sqlmock
}

func newVariantUsecase(t *testing.T) variantFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	variantRepo := &mock.ProductVariantRepositoryMock{}
	productRepo := &mock.ProductRepositoryMock{}

	u := &productvariantusecase.ProductVariantUsecaseImpl{
		Config:                   config.NewConfig(),
		DB:                       gormDB,
		ProductVariantRepository: variantRepo,
		ProductRepository:        productRepo,
	}

	return variantFakes{Usecase: u, Variant: variantRepo, Product: productRepo, DB: sqlMockDB}
}

func stubBeginCommit(f variantFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
