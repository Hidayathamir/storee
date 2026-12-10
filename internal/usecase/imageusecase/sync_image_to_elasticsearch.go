package imageusecase

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *ImageUsecaseImpl) SyncImageToElasticsearch(ctx context.Context, req dto.SyncImageToElasticsearchRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncImageToElasticsearch")
	}

	// An upload event can be delivered after the image was already deleted. The
	// table is the authority: indexing the event as-is would resurrect a document
	// that the delete path just removed, and the image would show up in Explore
	// again. A row that is gone (soft-deleted included) is therefore not indexed.
	image := entity.Image{}
	err = u.ImageRepository.FindByID(ctx, u.DB, &image, req.ID)
	if err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			return nil
		}
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncImageToElasticsearch")
	}

	imageDocument := dto.ImageDocument{}
	converter.DtoSyncImageToElasticsearchRequestToDtoImageDocument(req, &imageDocument)

	err = u.ImageSearch.IndexImage(ctx, &imageDocument)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncImageToElasticsearch")
	}

	return nil
}
