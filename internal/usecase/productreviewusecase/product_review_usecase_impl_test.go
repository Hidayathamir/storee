package productreviewusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestProductReviewUsecaseImpl_Create_Success_CompletedBuyer(t *testing.T) {
	f := newProductReviewUsecase(t)
	stubBeginCommit(f)
	f.Review.CreateFunc = func(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
		review.ID = 42
		require.Equal(t, int64(5), review.ProductID)
		require.Equal(t, int64(1), review.UserID)
		require.Equal(t, 5, review.Rating)
		require.Equal(t, "great", review.ReviewText)
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), dto.CreateProductReviewRequest{ProductID: 5, UserID: 1, Rating: 5, ReviewText: "great"})
	require.NoError(t, err)
	require.Equal(t, int64(42), res.ID)
	require.Equal(t, int64(5), res.ProductID)
	require.Equal(t, 5, res.Rating)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestProductReviewUsecaseImpl_Create_Fail_NoCompletedPurchase(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Review.CountCompletedPurchaseFunc = func(ctx context.Context, db *gorm.DB, productID int64, userID int64) (int64, error) {
		return 0, nil
	}
	f.Review.CreateFunc = func(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
		t.Fatal("must not insert without a completed purchase")
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateProductReviewRequest{ProductID: 5, UserID: 1, Rating: 5, ReviewText: "great"})
	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestProductReviewUsecaseImpl_Create_Fail_Duplicate(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Review.CreateFunc = func(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
		err := errkit.SetCode(errors.New("duplicate key"), http.StatusConflict)
		return errkit.AddFuncName(err, "productreviewusecase_test.TestProductReviewUsecaseImpl_Create_Fail_Duplicate")
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateProductReviewRequest{ProductID: 5, UserID: 1, Rating: 5, ReviewText: "again"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestProductReviewUsecaseImpl_Create_Fail_RatingOutOfRange(t *testing.T) {
	f := newProductReviewUsecase(t)

	_, err := f.Usecase.Create(context.Background(), dto.CreateProductReviewRequest{ProductID: 5, UserID: 1, Rating: 6, ReviewText: "x"})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductReviewUsecaseImpl_Create_Fail_UnknownProduct(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "productreviewusecase_test.TestProductReviewUsecaseImpl_Create_Fail_UnknownProduct")
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateProductReviewRequest{ProductID: 999, UserID: 1, Rating: 5})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func stubOwnReview(t *testing.T, f productReviewFakes) {
	t.Helper()
	f.Review.FindByIDAndUserIDFunc = func(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64, userID int64) error {
		review.ID = id
		review.ProductID = 5
		review.UserID = userID
		review.Rating = 4
		review.ReviewText = "old"
		return nil
	}
}

func TestProductReviewUsecaseImpl_Update_Success_Owner(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
	t.Cleanup(func() { require.Len(t, f.Changed.SendProductChangedCalls(), 1) })
	stubOwnReview(t, f)
	f.Review.UpdateFunc = func(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
		require.Equal(t, 2, review.Rating)
		require.Equal(t, "changed my mind", review.ReviewText)
		return nil
	}

	res, err := f.Usecase.Update(context.Background(), dto.UpdateProductReviewRequest{ID: 42, ProductID: 5, UserID: 1, Rating: 2, ReviewText: "changed my mind"})
	require.NoError(t, err)
	require.Equal(t, int64(42), res.ID)
	require.Equal(t, 2, res.Rating)
}

func TestProductReviewUsecaseImpl_Update_Fail_WrongProduct(t *testing.T) {
	f := newProductReviewUsecase(t)
	stubOwnReview(t, f)

	_, err := f.Usecase.Update(context.Background(), dto.UpdateProductReviewRequest{ID: 42, ProductID: 9, UserID: 1, Rating: 2})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductReviewUsecaseImpl_Delete_Success_Owner(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
	t.Cleanup(func() { require.Len(t, f.Changed.SendProductChangedCalls(), 1) })
	stubOwnReview(t, f)
	f.Review.DeleteByIDAndUserIDFunc = func(ctx context.Context, db *gorm.DB, id int64, userID int64) error {
		require.Equal(t, int64(42), id)
		require.Equal(t, int64(1), userID)
		return nil
	}

	err := f.Usecase.Delete(context.Background(), dto.DeleteProductReviewRequest{ID: 42, ProductID: 5, UserID: 1})
	require.NoError(t, err)
}

func TestProductReviewUsecaseImpl_Delete_Fail_NotOwner(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.Review.FindByIDAndUserIDFunc = func(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64, userID int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "productreviewusecase_test.TestProductReviewUsecaseImpl_Delete_Fail_NotOwner")
	}

	err := f.Usecase.Delete(context.Background(), dto.DeleteProductReviewRequest{ID: 42, ProductID: 5, UserID: 2})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductReviewUsecaseImpl_ListByProduct_Success_Pagination(t *testing.T) {
	f := newProductReviewUsecase(t)
	now := time.Now()
	f.Review.FindPageByProductIDFunc = func(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, productID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, 3, limit)
		*reviewList = entity.ProductReviewList{
			{ID: 3, ProductID: productID, UserID: 1, Rating: 5, CreatedAt: now},
			{ID: 2, ProductID: productID, UserID: 2, Rating: 4, CreatedAt: now},
			{ID: 1, ProductID: productID, UserID: 3, Rating: 3, CreatedAt: now},
		}
		return nil
	}

	res, err := f.Usecase.ListByProduct(context.Background(), dto.ListProductReviewsRequest{ProductID: 5, Limit: 2})
	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.True(t, res.HasMore)
	require.NotEmpty(t, res.NextCursor)
	decoded, ok, derr := pagination.Decode(res.NextCursor)
	require.NoError(t, derr)
	require.True(t, ok)
	require.Equal(t, int64(2), decoded.ID)
}

func TestProductReviewUsecaseImpl_ListByProduct_Fail_DraftHiddenFromGuest(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.Status = entity.ProductStatusDraft
		return nil
	}

	_, err := f.Usecase.ListByProduct(context.Background(), dto.ListProductReviewsRequest{ProductID: 5, IsOwner: false})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductReviewUsecaseImpl_GetSummary_Fail_DraftHiddenFromGuest(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.Status = entity.ProductStatusDraft
		return nil
	}

	_, err := f.Usecase.GetSummary(context.Background(), dto.GetProductReviewSummaryRequest{ProductID: 5, IsOwner: false})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductReviewUsecaseImpl_GetSummary_Success(t *testing.T) {
	f := newProductReviewUsecase(t)

	res, err := f.Usecase.GetSummary(context.Background(), dto.GetProductReviewSummaryRequest{ProductID: 5})
	require.NoError(t, err)
	require.Equal(t, int64(5), res.ProductID)
	require.InDelta(t, 4.5, res.AverageRating, 0.001)
	require.Equal(t, int64(2), res.ReviewCount)
}

func TestProductReviewUsecaseImpl_GetSummary_Fail_UnknownProduct(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "productreviewusecase_test.TestProductReviewUsecaseImpl_GetSummary_Fail_UnknownProduct")
	}

	_, err := f.Usecase.GetSummary(context.Background(), dto.GetProductReviewSummaryRequest{ProductID: 999})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}
