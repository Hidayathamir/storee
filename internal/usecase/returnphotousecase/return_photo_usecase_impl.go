package returnphotousecase

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	maxPhotos     = 5
	maxPhotoBytes = 10 << 20
)

var photoTypes = []string{"image/jpeg", "image/png", "image/webp", "image/gif"}

// Add stores one photo of the buyer while nobody decided the return yet.
func (u *ReturnPhotoUsecaseImpl) Add(ctx context.Context, req dto.AddReturnPhotoRequest) (dto.AddReturnPhotoResponse, error) {
	caller := "returnphotousecase.(*ReturnPhotoUsecaseImpl).Add"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.AddReturnPhotoResponse{}, errkit.AddFuncName(err, caller)
	}
	if len(req.Data) > maxPhotoBytes || !slices.Contains(photoTypes, http.DetectContentType(req.Data)) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("not an allowed photo"), http.StatusBadRequest), "send a JPEG, PNG, WebP or GIF photo of up to 10 MB")
		return dto.AddReturnPhotoResponse{}, errkit.AddFuncName(err, caller)
	}
	if err := u.DB.Transaction(func(tx *gorm.DB) error { return u.checkOpen(ctx, tx, req) }); err != nil {
		return dto.AddReturnPhotoResponse{}, errkit.AddFuncName(err, caller)
	}

	photo := entity.OrderReturnPhoto{OrderID: req.OrderID, PhotoKey: s3key.File(fmt.Sprintf("returns/%d", req.OrderID), "photo")}
	if err := u.ReturnStorage.UploadPhoto(ctx, photo.PhotoKey, req.Data); err != nil {
		return dto.AddReturnPhotoResponse{}, errkit.AddFuncName(err, caller)
	}
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		// The reason the order is checked again is because the seller can decide, or other photos can arrive, during a slow upload.
		if err := u.checkOpen(ctx, tx, req); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		if err := u.ReturnPhotoRepository.Create(ctx, tx, &photo); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		return nil
	})
	if err != nil {
		return dto.AddReturnPhotoResponse{}, errkit.AddFuncName(err, caller)
	}
	return dto.AddReturnPhotoResponse{ID: photo.ID}, nil
}

// checkOpen locks the order and refuses a photo from another user, for a decided return,
// or above the limit.
func (u *ReturnPhotoUsecaseImpl) checkOpen(ctx context.Context, tx *gorm.DB, req dto.AddReturnPhotoRequest) error {
	caller := "returnphotousecase.(*ReturnPhotoUsecaseImpl).checkOpen"
	order := entity.Order{}
	if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, req.OrderID); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	if order.UserID != req.UserID {
		return errkit.AddFuncName(errOrderNotFound(), caller)
	}
	if order.Status != entity.OrderStatusReturnRequested && order.Status != entity.OrderStatusReturnDisputed {
		const message = "the order has no open return"
		return errkit.AddFuncName(errkit.SetMessage(errkit.SetCode(errors.New(message), http.StatusConflict), message), caller)
	}
	count, err := u.ReturnPhotoRepository.CountByOrderID(ctx, tx, req.OrderID)
	if err != nil {
		return errkit.AddFuncName(err, caller)
	}
	if count >= maxPhotos {
		const message = "a return can have at most 5 photos"
		return errkit.AddFuncName(errkit.SetMessage(errkit.SetCode(errors.New(message), http.StatusConflict), message), caller)
	}
	return nil
}

// Get returns a photo to the buyer, the seller of the order, or an admin.
func (u *ReturnPhotoUsecaseImpl) Get(ctx context.Context, req dto.GetReturnPhotoRequest) (dto.PhotoResponse, error) {
	caller := "returnphotousecase.(*ReturnPhotoUsecaseImpl).Get"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PhotoResponse{}, errkit.AddFuncName(err, caller)
	}
	order := entity.Order{}
	if err := u.OrderRepository.FindByID(ctx, u.DB, &order, req.OrderID); err != nil {
		return dto.PhotoResponse{}, errkit.AddFuncName(err, caller)
	}
	isSeller := order.SellerID != nil && *order.SellerID == req.Actor.UserID
	if order.UserID != req.Actor.UserID && !isSeller && !req.Actor.IsAdmin {
		return dto.PhotoResponse{}, errkit.AddFuncName(errOrderNotFound(), caller)
	}
	photo := entity.OrderReturnPhoto{}
	if err := u.ReturnPhotoRepository.FindByIDAndOrderID(ctx, u.DB, &photo, req.ID, req.OrderID); err != nil {
		return dto.PhotoResponse{}, errkit.AddFuncName(err, caller)
	}
	data, err := u.ReturnStorage.DownloadPhoto(ctx, photo.PhotoKey)
	if err != nil {
		return dto.PhotoResponse{}, errkit.AddFuncName(err, caller)
	}
	return dto.PhotoResponse{Data: data, ContentType: http.DetectContentType(data)}, nil
}

func errOrderNotFound() error {
	return errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
}
