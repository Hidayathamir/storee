package productvariantusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productvariantusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewProductVariantUsecaseMwLogger(t *testing.T) {
	u := productvariantusecase.NewProductVariantUsecaseMwLogger(&mock.ProductVariantUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestProductVariantUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductVariantUsecaseMock{}
	u := &productvariantusecase.ProductVariantUsecaseMwLogger{Next: next}
	next.CreateFunc = func(ctx context.Context, req dto.CreateProductVariantRequest) (dto.ProductVariantResponse, error) {
		return dto.ProductVariantResponse{ID: 1}, nil
	}
	res, err := u.Create(context.Background(), dto.CreateProductVariantRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductVariantUsecaseMwLogger_Update(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductVariantUsecaseMock{}
	u := &productvariantusecase.ProductVariantUsecaseMwLogger{Next: next}
	next.UpdateFunc = func(ctx context.Context, req dto.UpdateProductVariantRequest) (dto.ProductVariantResponse, error) {
		return dto.ProductVariantResponse{ID: 1}, nil
	}
	res, err := u.Update(context.Background(), dto.UpdateProductVariantRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductVariantUsecaseMwLogger_Delete(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductVariantUsecaseMock{}
	u := &productvariantusecase.ProductVariantUsecaseMwLogger{Next: next}
	next.DeleteFunc = func(ctx context.Context, req dto.DeleteProductVariantRequest) error { return nil }
	err := u.Delete(context.Background(), dto.DeleteProductVariantRequest{})
	require.Nil(t, err)
}

func TestProductVariantUsecaseMwLogger_ListByProduct(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductVariantUsecaseMock{}
	u := &productvariantusecase.ProductVariantUsecaseMwLogger{Next: next}
	next.ListByProductFunc = func(ctx context.Context, req dto.ListProductVariantsRequest) (dto.ListProductVariantsResponse, error) {
		return dto.ListProductVariantsResponse{Items: []dto.ProductVariantResponse{{ID: 1}}}, nil
	}
	res, err := u.ListByProduct(context.Background(), dto.ListProductVariantsRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductVariantUsecaseMwLogger_DecrementStock(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductVariantUsecaseMock{}
	u := &productvariantusecase.ProductVariantUsecaseMwLogger{Next: next}
	next.DecrementStockFunc = func(ctx context.Context, req dto.DecrementVariantStockRequest) error { return nil }
	err := u.DecrementStock(context.Background(), dto.DecrementVariantStockRequest{})
	require.Nil(t, err)
}
