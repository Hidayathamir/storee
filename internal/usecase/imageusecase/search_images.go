package imageusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

// SearchImages matches a free-text query against image captions via
// Elasticsearch, ordered by relevance then recency. It shares Explore's cursor
// pagination, so results page through without duplicates.
func (u *ImageUsecaseImpl) SearchImages(ctx context.Context, req dto.SearchImagesRequest) (dto.SearchImagesResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SearchImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SearchImages")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SearchImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SearchImages")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// Elasticsearch is the source of truth here; fetch one extra hit to know
	// whether a further page exists.
	imageList := entity.ImageList{}
	err = u.ImageSearch.SearchImagesByCaption(ctx, &imageList, req.Query, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.SearchImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SearchImages")
	}

	imageList = liveImages(imageList)

	hasMore := len(imageList) > limit
	if hasMore {
		imageList = imageList[:limit]
	}

	res := dto.ImageResponseList{}
	converter.EntityImageListToDtoImageResponseList(imageList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(imageList) > 0 {
		last := imageList[len(imageList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}
