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

func (u *ImageUsecaseImpl) LikeComment(ctx context.Context, req dto.LikeCommentRequest) (dto.CommentLikeResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CommentLikeResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).LikeComment")
	}

	userAuth := ctxuserauth.Get(ctx)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		comment, err := u.findCommentForImage(ctx, tx, req.ImageID, req.CommentID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).LikeComment")
		}

		err = u.CommentLikeRepository.Create(ctx, tx, &entity.CommentLike{
			UserID:    userAuth.ID,
			CommentID: comment.ID,
		})
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).LikeComment")
		}

		return nil
	})
	if err != nil {
		return dto.CommentLikeResponse{}, err
	}

	likeCount, err := u.commentLikeCount(ctx, u.DB, req.CommentID)
	if err != nil {
		return dto.CommentLikeResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).LikeComment")
	}

	// Liking is idempotent, so after this call the current user has liked it.
	return dto.CommentLikeResponse{LikeCount: likeCount, Liked: true}, nil
}

func (u *ImageUsecaseImpl) UnlikeComment(ctx context.Context, req dto.UnlikeCommentRequest) (dto.CommentLikeResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CommentLikeResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UnlikeComment")
	}

	userAuth := ctxuserauth.Get(ctx)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		_, err := u.findCommentForImage(ctx, tx, req.ImageID, req.CommentID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UnlikeComment")
		}

		// Unliking something not liked is a no-op; RowsAffected 0 is fine.
		_, err = u.CommentLikeRepository.DeleteByUserIDAndCommentID(ctx, tx, userAuth.ID, req.CommentID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UnlikeComment")
		}

		return nil
	})
	if err != nil {
		return dto.CommentLikeResponse{}, err
	}

	likeCount, err := u.commentLikeCount(ctx, u.DB, req.CommentID)
	if err != nil {
		return dto.CommentLikeResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).UnlikeComment")
	}

	return dto.CommentLikeResponse{LikeCount: likeCount, Liked: false}, nil
}

// findCommentForImage enforces that the comment exists, isn't deleted, and
// belongs to the image. FindByID filters soft-deleted comments (gorm.DeletedAt).
func (u *ImageUsecaseImpl) findCommentForImage(ctx context.Context, db *gorm.DB, imageID int64, commentID int64) (entity.Comment, error) {
	comment := entity.Comment{}
	err := u.CommentRepository.FindByID(ctx, db, &comment, commentID)
	if err != nil {
		return entity.Comment{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findCommentForImage")
	}

	if comment.ImageID != imageID {
		err := errors.New("comment does not belong to this image")
		err = errkit.SetCode(err, http.StatusNotFound)
		return entity.Comment{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findCommentForImage")
	}

	return comment, nil
}

func (u *ImageUsecaseImpl) commentLikeCount(ctx context.Context, db *gorm.DB, commentID int64) (int, error) {
	counts, err := u.CommentLikeRepository.CountByCommentIDs(ctx, db, []int64{commentID})
	if err != nil {
		return 0, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).commentLikeCount")
	}
	return int(counts[commentID]), nil
}
