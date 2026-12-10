package imageusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *ImageUsecaseImpl) Unlike(ctx context.Context, req dto.UnlikeImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Unlike")
	}

	userAuth := ctxuserauth.Get(ctx)

	event := dto.ImageLikedEvent{
		UserID:  userAuth.ID,
		ImageID: req.ImageID,
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		deleted, err := u.LikeRepository.DeleteByUserIDAndImageID(ctx, tx, userAuth.ID, req.ImageID)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Unlike")
		}
		if deleted == 0 {
			err := errors.New("like not found")
			err = errkit.SetCode(err, http.StatusNotFound)
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Unlike")
		}

		// One decrement per row actually removed: rows left over from before the
		// active-edge unique index can be more than one, and a single decrement
		// would leave like_count permanently inflated.
		event.Count = -int(deleted)

		err = u.ImageProducer.SendImageLiked(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Unlike")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}
