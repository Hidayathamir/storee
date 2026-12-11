package productreviewusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productreviewusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewProductReviewUsecaseMwLogger(t *testing.T) {
	u := productreviewusecase.NewProductReviewUsecaseMwLogger(&mock.ProductReviewUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestProductReviewUsecaseMwLogger_CreateUpdateDeleteListSummary(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ProductReviewUsecaseMock{}
	u := &productreviewusecase.ProductReviewUsecaseMwLogger{Next: next}

	next.CreateFunc = func(ctx context.Context, req dto.CreateProductReviewRequest) (dto.ProductReviewResponse, error) {
		return dto.ProductReviewResponse{ID: 1}, nil
	}
	next.UpdateFunc = func(ctx context.Context, req dto.UpdateProductReviewRequest) (dto.ProductReviewResponse, error) {
		return dto.ProductReviewResponse{ID: 1}, nil
	}
	next.DeleteFunc = func(ctx context.Context, req dto.DeleteProductReviewRequest) error {
		return nil
	}
	next.ListByProductFunc = func(ctx context.Context, req dto.ListProductReviewsRequest) (dto.ListProductReviewsResponse, error) {
		return dto.ListProductReviewsResponse{Items: []dto.ProductReviewResponse{{ID: 1}}}, nil
	}
	next.GetSummaryFunc = func(ctx context.Context, req dto.GetProductReviewSummaryRequest) (dto.ProductReviewSummaryResponse, error) {
		return dto.ProductReviewSummaryResponse{ProductID: 5, AverageRating: 4.5, ReviewCount: 2}, nil
	}

	res, err := u.Create(context.Background(), dto.CreateProductReviewRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)

	res, err = u.Update(context.Background(), dto.UpdateProductReviewRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)

	require.Nil(t, u.Delete(context.Background(), dto.DeleteProductReviewRequest{}))

	list, err := u.ListByProduct(context.Background(), dto.ListProductReviewsRequest{})
	require.NotEmpty(t, list)
	require.Nil(t, err)

	summary, err := u.GetSummary(context.Background(), dto.GetProductReviewSummaryRequest{})
	require.NotEmpty(t, summary)
	require.Nil(t, err)
}
