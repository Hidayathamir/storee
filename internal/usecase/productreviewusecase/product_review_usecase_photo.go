package productreviewusecase

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxtx"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const maxPhotoBytes = 10 << 20

var photoTypes = []string{"image/jpeg", "image/png", "image/webp", "image/gif"}

// AddPhoto adds one photo to a review of the user.
func (u *ProductReviewUsecaseImpl) AddPhoto(ctx context.Context, req dto.AddReviewPhotoRequest) (dto.ProductReviewResponse, error) {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
	}
	if len(req.Data) > maxPhotoBytes || !slices.Contains(photoTypes, http.DetectContentType(req.Data)) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("not an allowed photo"), http.StatusBadRequest), "send a JPEG, PNG, WebP or GIF photo of up to 10 MB")
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
	}

	review := entity.ProductReview{}
	if err := u.ProductReviewRepository.FindByIDAndUserID(ctx, u.DB, &review, req.ReviewID, req.UserID); err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
	}
	if err := checkPhotoCount(review); err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
	}
	photo := entity.ProductReviewPhoto{
		ReviewID: review.ID,
		PhotoKey: s3key.File(fmt.Sprintf("reviews/%d", review.ID), "photo"),
	}
	if err := u.ReviewStorage.UploadPhoto(ctx, photo.PhotoKey, req.Data); err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
	}
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		review = entity.ProductReview{}
		if err := u.findOwnReview(ctx, tx, &review, req.ReviewID, req.ProductID, req.UserID); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
		}
		if err := checkPhotoCount(review); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
		}
		if err := u.ProductReviewRepository.CreatePhoto(ctx, tx, &photo); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
		}
		return nil
	})
	if err != nil {
		u.deleteFile(ctx, photo.PhotoKey)
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
	}
	review.Photos = append(review.Photos, photo)
	return u.response(ctx, review, "productreviewusecase.(*ProductReviewUsecaseImpl).AddPhoto")
}

// DeletePhoto removes one photo from a review of the user.
func (u *ProductReviewUsecaseImpl) DeletePhoto(ctx context.Context, req dto.DeleteReviewPhotoRequest) (dto.ProductReviewResponse, error) {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).DeletePhoto")
	}
	review := entity.ProductReview{}
	photo := entity.ProductReviewPhoto{}
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.findOwnReview(ctx, tx, &review, req.ReviewID, req.ProductID, req.UserID); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).DeletePhoto")
		}
		i := slices.IndexFunc(review.Photos, func(p entity.ProductReviewPhoto) bool { return p.ID == req.ID })
		if i < 0 {
			err := errkit.SetMessage(errkit.SetCode(errors.New("photo not found"), http.StatusNotFound), "photo not found")
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).DeletePhoto")
		}
		photo = review.Photos[i]
		if err := u.ProductReviewRepository.DeletePhoto(ctx, tx, &photo); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).DeletePhoto")
		}
		review.Photos = slices.Delete(review.Photos, i, i+1)
		return nil
	})
	if err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).DeletePhoto")
	}
	u.deleteFile(ctx, photo.PhotoKey)
	return u.response(ctx, review, "productreviewusecase.(*ProductReviewUsecaseImpl).DeletePhoto")
}

// Reply stores the one public answer of the seller. A second reply replaces the first,
// and only the first one is news for the buyer.
func (u *ProductReviewUsecaseImpl) Reply(ctx context.Context, req dto.ReplyToReviewRequest) (dto.ProductReviewResponse, error) {
	req.Text = strings.TrimSpace(req.Text)
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Reply")
	}
	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, req.ProductID); err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Reply")
	}
	// The reason an admin cannot reply is because the reply speaks for the shop.
	if err := (dto.Actor{UserID: req.UserID}).Authorize(product.SellerID); err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Reply")
	}
	review := entity.ProductReview{}
	txCtx := ctx
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		txCtx = ctxtx.WithTx(ctx, tx)
		if err := u.findReview(ctx, tx, &review, req.ReviewID, req.ProductID); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Reply")
		}
		isFirst := review.SellerRepliedAt == nil
		now := time.Now()
		review.SellerReply, review.SellerRepliedAt = req.Text, &now
		if err := u.ProductReviewRepository.SetReply(ctx, tx, &review); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Reply")
		}
		if !isFirst {
			return nil
		}
		event := dto.ReviewRepliedEvent{UserID: review.UserID, ProductID: product.ID, ProductName: product.Name}
		if err := u.NotificationUsecase.RecordReviewReply(txCtx, event); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Reply")
		}
		return nil
	})
	if err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Reply")
	}
	ctxtx.RunAfterCommitHooks(txCtx)
	return u.response(ctx, review, "productreviewusecase.(*ProductReviewUsecaseImpl).Reply")
}

func checkPhotoCount(review entity.ProductReview) error {
	if len(review.Photos) < dto.MaxReviewPhotos {
		return nil
	}
	message := fmt.Sprintf("a review can have %d photos", dto.MaxReviewPhotos)
	return errkit.SetMessage(errkit.SetCode(errors.New(message), http.StatusConflict), message)
}

func errReviewNotFound() error {
	return errkit.SetMessage(errkit.SetCode(errors.New("product review not found"), http.StatusNotFound), "product review not found")
}

func (u *ProductReviewUsecaseImpl) findReview(ctx context.Context, tx *gorm.DB, review *entity.ProductReview, id int64, productID int64) error {
	if err := u.ProductReviewRepository.FindByIDForUpdate(ctx, tx, review, id); err != nil {
		return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).findReview")
	}
	if review.ProductID != productID {
		return errkit.AddFuncName(errReviewNotFound(), "productreviewusecase.(*ProductReviewUsecaseImpl).findReview")
	}
	return nil
}

func (u *ProductReviewUsecaseImpl) findOwnReview(ctx context.Context, tx *gorm.DB, review *entity.ProductReview, id int64, productID int64, userID int64) error {
	if err := u.findReview(ctx, tx, review, id, productID); err != nil {
		return err
	}
	if review.UserID != userID {
		return errkit.AddFuncName(errReviewNotFound(), "productreviewusecase.(*ProductReviewUsecaseImpl).findOwnReview")
	}
	return nil
}

// deleteFile only logs a failure, because a file without a review harms nobody.
func (u *ProductReviewUsecaseImpl) deleteFile(ctx context.Context, key string) {
	if err := u.ReviewStorage.DeletePhoto(ctx, key); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Warn("review photo delete failed")
	}
}
