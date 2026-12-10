package repostusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *RepostUsecaseImpl) Repost(ctx context.Context, req dto.RepostImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Repost")
	}

	// FindByID excludes soft-deleted images, so a deleted original cannot be
	// reposted.
	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Repost")
	}

	repost := entity.Repost{}
	converter.DtoRepostImageRequestToEntityRepost(ctx, req, &repost)

	err = u.RepostRepository.Create(ctx, u.DB, &repost)
	if errors.Is(err, repository.ErrAlreadyExists) {
		// Already reposted: the unique constraint made the insert a no-op, which
		// is the desired idempotent result.
		return nil
	}
	if err != nil {
		return errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).Repost")
	}

	return nil
}
