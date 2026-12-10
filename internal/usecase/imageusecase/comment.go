package imageusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *ImageUsecaseImpl) Comment(ctx context.Context, req dto.CommentImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
	}

	comment := entity.Comment{}
	converter.DtoCommentImageRequestToEntityComment(ctx, req, &comment)

	event := dto.ImageCommentedEvent{}
	converter.EntityCommentToDtoImageCommentedEvent(comment, &event)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if req.ParentCommentID != nil {
			err := u.validateParentComment(ctx, tx, req.ImageID, *req.ParentCommentID)
			if err != nil {
				return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
			}
		}

		err := u.CommentRepository.Create(ctx, tx, &comment)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
		}

		err = u.ImageProducer.SendImageCommented(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceComment, comment.ID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Comment")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

// validateParentComment enforces Instagram-style one-level replies: the parent
// must exist, belong to the same image, and itself be top-level.
func (u *ImageUsecaseImpl) validateParentComment(ctx context.Context, tx *gorm.DB, imageID int64, parentCommentID int64) error {
	parent := entity.Comment{}
	err := u.CommentRepository.FindByID(ctx, tx, &parent, parentCommentID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).validateParentComment")
	}

	if parent.ImageID != imageID {
		err := errors.New("parent comment does not belong to this image")
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).validateParentComment")
	}

	if parent.ParentCommentID != nil {
		err := errors.New("replies to replies are not allowed")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).validateParentComment")
	}

	return nil
}
