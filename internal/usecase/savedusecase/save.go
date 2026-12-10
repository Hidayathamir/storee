package savedusecase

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

func (u *SavedUsecaseImpl) Save(ctx context.Context, req dto.SaveImageRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "savedusecase.(*SavedUsecaseImpl).Save")
	}

	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "savedusecase.(*SavedUsecaseImpl).Save")
	}

	savedPost := entity.SavedPost{}
	converter.DtoSaveImageRequestToEntitySavedPost(ctx, req, &savedPost)

	err = u.SavedRepository.Create(ctx, u.DB, &savedPost)
	if errors.Is(err, repository.ErrAlreadyExists) {
		// Already saved: the unique constraint made the insert a no-op, which is
		// the desired idempotent result.
		return nil
	}
	if err != nil {
		return errkit.AddFuncName(err, "savedusecase.(*SavedUsecaseImpl).Save")
	}

	return nil
}
