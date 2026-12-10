package imageusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *ImageUsecaseImpl) UpdateImage(ctx context.Context, req dto.UpdateImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
	}

	userAuth := ctxuserauth.Get(ctx)

	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
	}

	if image.UserID != userAuth.ID {
		err := errors.New("only the owner may edit this image")
		err = errkit.SetCode(err, http.StatusForbidden)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
	}

	// The caption and its derived hashtag links move together: a reader must
	// never see the new tags on the old caption, or the reverse.
	tagsProvided := req.TaggedUserIDs != nil || req.Tags != nil
	taggedUserIDs := []int64{}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.ImageRepository.UpdateCaptionByID(ctx, tx, req.ID, req.Caption)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
		}

		if tagsProvided {
			taggedUserIDs, err = u.replaceImageTags(ctx, tx, req.ID, imageTagsFromRequest(req.TaggedUserIDs, req.Tags))
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
			}
		}

		syncReq := dto.SyncImageHashtagsRequest{ImageID: req.ID, Caption: req.Caption}
		err = u.HashtagUsecase.SyncImageHashtags(ctx, tx, syncReq)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceImage, req.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImage")
		}

		return nil
	})
	if err != nil {
		return err
	}

	if tagsProvided {
		err = u.syncTagNotifications(ctx, image.ID, userAuth.ID, taggedUserIDs)
		if err != nil {
			return err
		}
	}

	return nil
}
