package productreviewusecase_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var png = []byte("\x89PNG\r\n\x1a\n photo")

// stubReview makes review 42 of user 1 for product 5 with the given number of photos.
func stubReview(f productReviewFakes, photos int) {
	find := func(review *entity.ProductReview, id int64) {
		*review = entity.ProductReview{ID: id, ProductID: 5, UserID: 1, Rating: 4}
		for i := range photos {
			review.Photos = append(review.Photos, entity.ProductReviewPhoto{ID: int64(i + 1), ReviewID: id, PhotoKey: "reviews/42/p" + string(rune('1'+i))})
		}
	}
	f.Review.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, review *entity.ProductReview, id int64) error {
		find(review, id)
		return nil
	}
	f.Review.FindByIDAndUserIDFunc = func(_ context.Context, _ *gorm.DB, review *entity.ProductReview, id int64, userID int64) error {
		if userID != 1 {
			return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		}
		find(review, id)
		return nil
	}
	f.Review.CreatePhotoFunc = func(_ context.Context, _ *gorm.DB, photo *entity.ProductReviewPhoto) error {
		photo.ID = 9
		return nil
	}
}

func requireCode(t *testing.T, want int, err error) {
	t.Helper()
	require.Error(t, err)
	require.Equal(t, want, errkit.GetHTTPError(err).HTTPCode)
}

func TestProductReviewUsecaseImpl_AddPhoto(t *testing.T) {
	req := dto.AddReviewPhotoRequest{ReviewID: 42, ProductID: 5, UserID: 1, Data: png}

	f := newProductReviewUsecase(t)
	stubReview(f, 1)
	stubBeginCommit(f)
	res, err := f.Usecase.AddPhoto(context.Background(), req)
	require.NoError(t, err)
	require.Len(t, res.Photos, 2)
	require.Equal(t, int64(9), res.Photos[1].ID)
	key := f.Storage.UploadPhotoCalls()[0].Key
	require.True(t, strings.HasPrefix(key, "reviews/42/"))
	require.True(t, strings.HasSuffix(res.Photos[1].URL, key))
	require.Equal(t, dto.ReviewAuthor{Name: "Buyer", AvatarURL: "https://cdn.example/b.png"}, res.Author)

	for name, tc := range map[string]struct {
		change func(*dto.AddReviewPhotoRequest)
		photos int
		want   int
	}{
		"not a photo":     {func(r *dto.AddReviewPhotoRequest) { r.Data = []byte("<svg onload=alert(1)>") }, 0, http.StatusBadRequest},
		"too large":       {func(r *dto.AddReviewPhotoRequest) { r.Data = append(append([]byte{}, png...), make([]byte, 10<<20)...) }, 0, http.StatusBadRequest},
		"other user":      {func(r *dto.AddReviewPhotoRequest) { r.UserID = 2 }, 0, http.StatusNotFound},
		"too many photos": {func(*dto.AddReviewPhotoRequest) {}, 5, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			f := newProductReviewUsecase(t)
			stubReview(f, tc.photos)
			bad := req
			tc.change(&bad)
			_, err := f.Usecase.AddPhoto(context.Background(), bad)
			requireCode(t, tc.want, err)
			require.Empty(t, f.Storage.UploadPhotoCalls())
		})
	}
}

// TestProductReviewUsecaseImpl_AddPhoto_Race fills the review between the first check and the lock.
func TestProductReviewUsecaseImpl_AddPhoto_Race(t *testing.T) {
	f := newProductReviewUsecase(t)
	stubReview(f, 5)
	f.Review.FindByIDAndUserIDFunc = func(_ context.Context, _ *gorm.DB, review *entity.ProductReview, id int64, _ int64) error {
		*review = entity.ProductReview{ID: id, ProductID: 5, UserID: 1}
		return nil
	}
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	_, err := f.Usecase.AddPhoto(context.Background(), dto.AddReviewPhotoRequest{ReviewID: 42, ProductID: 5, UserID: 1, Data: png})
	requireCode(t, http.StatusConflict, err)
	require.Empty(t, f.Review.CreatePhotoCalls())
	require.Equal(t, f.Storage.UploadPhotoCalls()[0].Key, f.Storage.DeletePhotoCalls()[0].Key)
}

func TestProductReviewUsecaseImpl_DeletePhoto(t *testing.T) {
	f := newProductReviewUsecase(t)
	stubReview(f, 2)
	f.Review.DeletePhotoFunc = func(_ context.Context, _ *gorm.DB, photo *entity.ProductReviewPhoto) error {
		require.Equal(t, int64(1), photo.ID)
		return nil
	}
	stubBeginCommit(f)
	res, err := f.Usecase.DeletePhoto(context.Background(), dto.DeleteReviewPhotoRequest{ID: 1, ReviewID: 42, ProductID: 5, UserID: 1})
	require.NoError(t, err)
	require.Len(t, res.Photos, 1)
	require.Equal(t, int64(2), res.Photos[0].ID)
	require.Equal(t, "reviews/42/p1", f.Storage.DeletePhotoCalls()[0].Key)

	for _, req := range []dto.DeleteReviewPhotoRequest{
		{ID: 7, ReviewID: 42, ProductID: 5, UserID: 1},
		{ID: 1, ReviewID: 42, ProductID: 5, UserID: 2},
		{ID: 1, ReviewID: 42, ProductID: 6, UserID: 1},
	} {
		f.DB.ExpectBegin()
		f.DB.ExpectRollback()
		_, err := f.Usecase.DeletePhoto(context.Background(), req)
		requireCode(t, http.StatusNotFound, err)
	}
	require.Len(t, f.Review.DeletePhotoCalls(), 1)
	require.Len(t, f.Storage.DeletePhotoCalls(), 1)
}

func TestProductReviewUsecaseImpl_Delete(t *testing.T) {
	for name, tc := range map[string]struct {
		actor     dto.Actor
		productID int64
		ok        bool
	}{
		"author":        {dto.Actor{UserID: 1}, 5, true},
		"admin":         {dto.Actor{UserID: 8, IsAdmin: true}, 5, true},
		"other user":    {dto.Actor{UserID: 2}, 5, false},
		"wrong product": {dto.Actor{UserID: 1}, 6, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := newProductReviewUsecase(t)
			stubReview(f, 2)
			f.Review.DeleteByIDAndUserIDFunc = func(_ context.Context, _ *gorm.DB, id int64, userID int64) error {
				require.Equal(t, []int64{42, 1}, []int64{id, userID})
				return nil
			}
			f.DB.ExpectBegin()
			if tc.ok {
				f.DB.ExpectCommit()
			} else {
				f.DB.ExpectRollback()
			}
			err := f.Usecase.Delete(context.Background(), dto.DeleteProductReviewRequest{ID: 42, ProductID: tc.productID, Actor: tc.actor})
			if !tc.ok {
				requireCode(t, http.StatusNotFound, err)
				require.Empty(t, f.Review.DeleteByIDAndUserIDCalls())
				require.Empty(t, f.Storage.DeletePhotoCalls())
				return
			}
			require.NoError(t, err)
			require.Len(t, f.Changed.SendProductChangedCalls(), 1)
			require.Len(t, f.Storage.DeletePhotoCalls(), 2)
		})
	}
}

func TestProductReviewUsecaseImpl_Delete_KeepsFilesWhenItFails(t *testing.T) {
	f := newProductReviewUsecase(t)
	stubReview(f, 1)
	f.Review.DeleteByIDAndUserIDFunc = func(context.Context, *gorm.DB, int64, int64) error { return errors.New("boom") }
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	require.Error(t, f.Usecase.Delete(context.Background(), dto.DeleteProductReviewRequest{ID: 42, ProductID: 5, Actor: dto.Actor{UserID: 1}}))
	require.Empty(t, f.Storage.DeletePhotoCalls())
}

func TestProductReviewUsecaseImpl_Reply(t *testing.T) {
	seller := int64(7)
	newFakes := func() productReviewFakes {
		f := newProductReviewUsecase(t)
		stubReview(f, 0)
		f.Product.FindByIDFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
			*product = entity.Product{ID: id, Name: "Lamp", SellerID: &seller}
			return nil
		}
		f.Review.SetReplyFunc = func(context.Context, *gorm.DB, *entity.ProductReview) error { return nil }
		return f
	}
	f := newFakes()
	stubBeginCommit(f)
	res, err := f.Usecase.Reply(context.Background(), dto.ReplyToReviewRequest{ReviewID: 42, ProductID: 5, UserID: seller, Text: " Thank you "})
	require.NoError(t, err)
	require.Equal(t, "Thank you", res.SellerReply)
	require.NotNil(t, res.SellerRepliedAt)
	require.Equal(t, "Thank you", f.Review.SetReplyCalls()[0].Review.SellerReply)
	require.Len(t, f.Notices.RecordReviewReplyCalls(), 1)
	require.Equal(t, dto.ReviewRepliedEvent{UserID: res.UserID, ProductID: 5, ProductName: "Lamp"}, f.Notices.RecordReviewReplyCalls()[0].Req)

	find := f.Review.FindByIDForUpdateFunc
	f.Review.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64) error {
		now := time.Now()
		review.SellerRepliedAt = &now
		err := find(ctx, db, review, id)
		review.SellerRepliedAt = &now
		return err
	}
	stubBeginCommit(f)
	_, err = f.Usecase.Reply(context.Background(), dto.ReplyToReviewRequest{ReviewID: 42, ProductID: 5, UserID: seller, Text: "Thanks again"})
	require.NoError(t, err)
	require.Len(t, f.Notices.RecordReviewReplyCalls(), 1, "a changed reply is no news")

	for name, tc := range map[string]struct {
		req  dto.ReplyToReviewRequest
		want int
	}{
		"empty":      {dto.ReplyToReviewRequest{ReviewID: 42, ProductID: 5, UserID: seller, Text: "  "}, http.StatusBadRequest},
		"too long":   {dto.ReplyToReviewRequest{ReviewID: 42, ProductID: 5, UserID: seller, Text: strings.Repeat("a", 2001)}, http.StatusBadRequest},
		"other user": {dto.ReplyToReviewRequest{ReviewID: 42, ProductID: 5, UserID: 1, Text: "hi"}, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFakes()
			_, err := f.Usecase.Reply(context.Background(), tc.req)
			requireCode(t, tc.want, err)
			require.Empty(t, f.Review.SetReplyCalls())
		})
	}

	f = newFakes()
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	_, err = f.Usecase.Reply(context.Background(), dto.ReplyToReviewRequest{ReviewID: 42, ProductID: 6, UserID: seller, Text: "hi"})
	requireCode(t, http.StatusNotFound, err)
	require.Empty(t, f.Review.SetReplyCalls())
}

func TestProductReviewUsecaseImpl_ListBySeller(t *testing.T) {
	f := newProductReviewUsecase(t)
	f.Review.FindPageBySellerIDFunc = func(_ context.Context, _ *gorm.DB, list *entity.ProductReviewList, sellerID int64, unanswered bool, _ pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, int64(7), sellerID)
		require.True(t, unanswered)
		require.False(t, hasCursor)
		require.Equal(t, 2, limit)
		*list = entity.ProductReviewList{{ID: 3, ProductID: 5, UserID: 1}, {ID: 2, ProductID: 6, UserID: 1}}
		return nil
	}
	f.Product.FindByIDsFunc = func(_ context.Context, _ *gorm.DB, products *entity.ProductList, ids []int64) error {
		require.Equal(t, []int64{5}, ids)
		*products = entity.ProductList{{ID: 5, Name: "Lamp"}}
		return nil
	}
	res, err := f.Usecase.ListBySeller(context.Background(), dto.ListSellerReviewsRequest{SellerID: 7, Unanswered: true, Limit: 1})
	require.NoError(t, err)
	require.True(t, res.HasMore)
	require.NotEmpty(t, res.NextCursor)
	require.Len(t, res.Items, 1)
	require.Equal(t, "Lamp", res.Items[0].ProductName)
}

func TestProductReviewUsecaseImpl_GetMine(t *testing.T) {
	f := newProductReviewUsecase(t)
	own, bought := int64(0), int64(0)
	f.Review.FindByProductIDAndUserIDFunc = func(_ context.Context, _ *gorm.DB, review *entity.ProductReview, productID int64, userID int64) error {
		require.Equal(t, []int64{5, 1}, []int64{productID, userID})
		*review = entity.ProductReview{ID: own, ProductID: productID, UserID: userID, Rating: 4}
		return nil
	}
	f.Review.CountCompletedPurchaseFunc = func(_ context.Context, _ *gorm.DB, productID int64, userID int64) (int64, error) {
		require.Equal(t, []int64{5, 1}, []int64{productID, userID})
		return bought, nil
	}
	req := dto.GetMyReviewRequest{ProductID: 5, UserID: 1}
	res, err := f.Usecase.GetMine(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, dto.MyReviewResponse{}, res)

	bought = 2
	res, err = f.Usecase.GetMine(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, dto.MyReviewResponse{CanReview: true}, res)

	own = 42
	res, err = f.Usecase.GetMine(context.Background(), req)
	require.NoError(t, err)
	require.False(t, res.CanReview)
	require.Equal(t, int64(42), res.Review.ID)
	require.Equal(t, "Buyer", res.Review.Author.Name)
}
