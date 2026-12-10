package categoryusecase_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/categoryusecase"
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

func newCategoryUsecase(t *testing.T) (*categoryusecase.CategoryUsecaseImpl, *mock.CategoryRepositoryMock, sqlmock.Sqlmock) {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	repo := &mock.CategoryRepositoryMock{}

	u := &categoryusecase.CategoryUsecaseImpl{
		Config:             config.NewConfig(),
		DB:                 gormDB,
		CategoryRepository: repo,
	}

	return u, repo, sqlMockDB
}

func categoryPtr(id int64) *int64 {
	return &id
}
