package productsearchusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productsearchusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewProductSearchUsecaseMwLogger(t *testing.T) {
	u := productsearchusecase.NewProductSearchUsecaseMwLogger(&mock.ProductSearchUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestProductSearchUsecaseMwLogger_Search(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductSearchUsecaseMock{}
	u := &productsearchusecase.ProductSearchUsecaseMwLogger{Next: next}
	next.SearchFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResponse, error) {
		return dto.SearchProductsResponse{Total: 1}, nil
	}
	res, err := u.Search(context.Background(), dto.SearchProductsRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestProductSearchUsecaseMwLogger_Reindex(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductSearchUsecaseMock{}
	u := &productsearchusecase.ProductSearchUsecaseMwLogger{Next: next}
	next.ReindexFunc = func(ctx context.Context) (dto.ReindexProductsResponse, error) {
		return dto.ReindexProductsResponse{Indexed: 2}, nil
	}
	res, err := u.Reindex(context.Background())
	require.Equal(t, int64(2), res.Indexed)
	require.Nil(t, err)
}
