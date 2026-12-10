package imageusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *ImageUsecaseImpl) DeleteImage(ctx context.Context, req dto.DeleteImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
	}

	userAuth := ctxuserauth.Get(ctx)

	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
	}

	if image.UserID != userAuth.ID {
		err := errors.New("only the owner may delete this image")
		err = errkit.SetCode(err, http.StatusForbidden)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
	}

	// De-index first: a search failure rolls the delete back, so the API never
	// reports success while the image is still served by Explore. The reverse
	// order (row gone, document left behind) would be silent exposure. The S3
	// object is cleaned up asynchronously via the outbox, so a storage failure
	// never blocks the delete.
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.ImageSearch.DeleteImage(ctx, image.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		err = u.ImageRepository.DeleteByID(ctx, tx, &image)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		err = u.ImageTagRepository.DeleteByImageID(ctx, tx, image.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		removeReq := dto.RemoveImageHashtagsRequest{ImageID: image.ID}
		err = u.HashtagUsecase.RemoveImageHashtags(ctx, tx, removeReq)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		event := dto.ImageDeletedEvent{}
		converter.EntityImageToDtoImageDeletedEvent(image, &event)

		err = u.ImageProducer.SendImageDeleted(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceImage, image.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).DeleteImage")
		}

		return nil
	})
	if err != nil {
		return err
	}

	err = u.syncTagNotifications(ctx, image.ID, userAuth.ID, nil)
	if err != nil {
		return err
	}

	return nil
}
