package imageusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *ImageUsecaseImpl) BatchUpdateImageLikeCount(ctx context.Context, req dto.BatchUpdateImageLikeCountRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).BatchUpdateImageLikeCount")
	}

	for _, v := range req.ImageIncreaseLikeCountList {
		err = u.reconcileLikeCount(ctx, v.ImageID)
		if err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithField("v", v).Warn()
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).BatchUpdateImageLikeCount")
		}
	}

	return nil
}

// reconcileLikeCount sets images.like_count to the number of active like rows
// instead of applying the event's delta verbatim: a duplicated, replayed or
// lost event then cannot drift the counter away from the likes table.
func (u *ImageUsecaseImpl) reconcileLikeCount(ctx context.Context, imageID int64) error {
	image := entity.Image{}
	err := u.ImageRepository.FindByID(ctx, u.DB, &image, imageID)
	if err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			logkit.Logger.WithContext(ctx).WithField("image_id", imageID).Warn("image not found, skip like count reconcile")
			return nil
		}
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).reconcileLikeCount")
	}

	likeList := entity.LikeList{}
	// A negative limit means no limit; the row count itself is the truth we want.
	err = u.LikeRepository.FindByImageID(ctx, u.DB, &likeList, imageID, time.Time{}, 0, -1)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).reconcileLikeCount")
	}

	delta := len(likeList) - image.LikeCount
	if delta == 0 {
		return nil
	}

	err = u.ImageRepository.IncrementLikeCountByID(ctx, u.DB, imageID, delta)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).reconcileLikeCount")
	}

	return nil
}
