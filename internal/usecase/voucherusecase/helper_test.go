package voucherusecase_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/voucherusecase"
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

type voucherFakes struct {
	Usecase *voucherusecase.VoucherUsecaseImpl
	Voucher *mock.VoucherRepositoryMock
	DB      sqlmock.Sqlmock
}

func newVoucherUsecase(t *testing.T) voucherFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	voucherRepo := &mock.VoucherRepositoryMock{}

	u := &voucherusecase.VoucherUsecaseImpl{
		Config:            config.NewConfig(),
		DB:                gormDB,
		VoucherRepository: voucherRepo,
	}

	return voucherFakes{Usecase: u, Voucher: voucherRepo, DB: sqlMockDB}
}
