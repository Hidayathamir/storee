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

func (u *ImageUsecaseImpl) UpdateImageComment(ctx context.Context, req dto.UpdateImageCommentRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
	}

	userAuth := ctxuserauth.Get(ctx)

	comment := entity.Comment{}
	err = u.CommentRepository.FindByID(ctx, u.DB, &comment, req.CommentID)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
	}

	if comment.ImageID != req.ImageID {
		err := errors.New("comment does not belong to this image")
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
	}

	if comment.UserID != userAuth.ID {
		err := errors.New("only the comment owner may edit this comment")
		err = errkit.SetCode(err, http.StatusForbidden)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.CommentRepository.UpdateCommentByID(ctx, tx, req.CommentID, req.Comment)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
		}

		err = u.sendMentionSync(ctx, tx, entity.NotificationSourceComment, req.CommentID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UpdateImageComment")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}
