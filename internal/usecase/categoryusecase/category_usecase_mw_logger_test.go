package categoryusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/categoryusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewCategoryUsecaseMwLogger(t *testing.T) {
	u := categoryusecase.NewCategoryUsecaseMwLogger(&mock.CategoryUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestCategoryUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.CategoryUsecaseMock{}
	u := &categoryusecase.CategoryUsecaseMwLogger{
		Next: Next,
	}
	Next.CreateFunc = func(ctx context.Context, req dto.CreateCategoryRequest) (dto.CategoryResponse, error) {
		return dto.CategoryResponse{ID: 1}, nil
	}
	res, err := u.Create(context.Background(), dto.CreateCategoryRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestCategoryUsecaseMwLogger_Update(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.CategoryUsecaseMock{}
	u := &categoryusecase.CategoryUsecaseMwLogger{
		Next: Next,
	}
	Next.UpdateFunc = func(ctx context.Context, req dto.UpdateCategoryRequest) (dto.CategoryResponse, error) {
		return dto.CategoryResponse{ID: 1}, nil
	}
	res, err := u.Update(context.Background(), dto.UpdateCategoryRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestCategoryUsecaseMwLogger_Delete(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.CategoryUsecaseMock{}
	u := &categoryusecase.CategoryUsecaseMwLogger{
		Next: Next,
	}
	Next.DeleteFunc = func(ctx context.Context, req dto.DeleteCategoryRequest) error {
		return nil
	}
	err := u.Delete(context.Background(), dto.DeleteCategoryRequest{})
	require.Nil(t, err)
}

func TestCategoryUsecaseMwLogger_GetByID(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.CategoryUsecaseMock{}
	u := &categoryusecase.CategoryUsecaseMwLogger{
		Next: Next,
	}
	Next.GetByIDFunc = func(ctx context.Context, req dto.GetCategoryRequest) (dto.CategoryResponse, error) {
		return dto.CategoryResponse{ID: 1}, nil
	}
	res, err := u.GetByID(context.Background(), dto.GetCategoryRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestCategoryUsecaseMwLogger_Tree(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.CategoryUsecaseMock{}
	u := &categoryusecase.CategoryUsecaseMwLogger{
		Next: Next,
	}
	Next.TreeFunc = func(ctx context.Context) ([]dto.CategoryResponse, error) {
		return []dto.CategoryResponse{{ID: 1}}, nil
	}
	res, err := u.Tree(context.Background())
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
