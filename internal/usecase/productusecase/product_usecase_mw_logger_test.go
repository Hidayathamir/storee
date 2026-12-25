package productusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewProductUsecaseMwLogger(t *testing.T) {
	u := productusecase.NewProductUsecaseMwLogger(&mock.ProductUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestProductUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductUsecaseMock{}
	u := &productusecase.ProductUsecaseMwLogger{Next: next}
	next.CreateFunc = func(ctx context.Context, req dto.CreateProductRequest) (dto.ProductResponse, error) {
		return dto.ProductResponse{ID: 1}, nil
	}
	res, err := u.Create(context.Background(), dto.CreateProductRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductUsecaseMwLogger_Update(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductUsecaseMock{}
	u := &productusecase.ProductUsecaseMwLogger{Next: next}
	next.UpdateFunc = func(ctx context.Context, req dto.UpdateProductRequest) (dto.ProductResponse, error) {
		return dto.ProductResponse{ID: 1}, nil
	}
	res, err := u.Update(context.Background(), dto.UpdateProductRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductUsecaseMwLogger_Delete(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductUsecaseMock{}
	u := &productusecase.ProductUsecaseMwLogger{Next: next}
	next.DeleteFunc = func(ctx context.Context, req dto.DeleteProductRequest) error { return nil }
	err := u.Delete(context.Background(), dto.DeleteProductRequest{})
	require.Nil(t, err)
}

func TestProductUsecaseMwLogger_GetByID(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductUsecaseMock{}
	u := &productusecase.ProductUsecaseMwLogger{Next: next}
	next.GetByIDFunc = func(ctx context.Context, req dto.GetProductRequest) (dto.ProductResponse, error) {
		return dto.ProductResponse{ID: 1}, nil
	}
	res, err := u.GetByID(context.Background(), dto.GetProductRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductUsecaseMwLogger_List(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductUsecaseMock{}
	u := &productusecase.ProductUsecaseMwLogger{Next: next}
	next.ListFunc = func(ctx context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error) {
		return dto.ListProductsResponse{Items: []dto.ProductResponse{{ID: 1}}}, nil
	}
	res, err := u.List(context.Background(), dto.ListProductsRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductUsecaseMwLogger_UploadImage(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductUsecaseMock{}
	u := &productusecase.ProductUsecaseMwLogger{Next: next}
	next.UploadImageFunc = func(ctx context.Context, req dto.UploadProductImageRequest) (dto.ProductResponse, error) {
		return dto.ProductResponse{ID: 1, Images: []string{"http://cdn/a.jpg"}}, nil
	}
	res, err := u.UploadImage(context.Background(), dto.UploadProductImageRequest{ProductID: 1})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductUsecaseMwLogger_DeleteImage(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductUsecaseMock{}
	u := &productusecase.ProductUsecaseMwLogger{Next: next}
	next.DeleteImageFunc = func(ctx context.Context, req dto.DeleteProductImageRequest) (dto.ProductResponse, error) {
		return dto.ProductResponse{ID: 1, Images: []string{"http://cdn/a.jpg"}}, nil
	}
	res, err := u.DeleteImage(context.Background(), dto.DeleteProductImageRequest{ProductID: 1})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
