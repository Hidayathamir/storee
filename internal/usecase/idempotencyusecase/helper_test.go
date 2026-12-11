package idempotencyusecase_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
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

type idempotencyFakes struct {
	Usecase *idempotencyusecase.IdempotencyUsecaseImpl
	Repo    *mock.IdempotencyRepositoryMock
	DB      sqlmock.Sqlmock
}

func newIdempotencyUsecase(t *testing.T) idempotencyFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	repo := &mock.IdempotencyRepositoryMock{}

	u := &idempotencyusecase.IdempotencyUsecaseImpl{
		Config:                config.NewConfig(),
		DB:                    gormDB,
		IdempotencyRepository: repo,
	}

	return idempotencyFakes{Usecase: u, Repo: repo, DB: sqlMockDB}
}
