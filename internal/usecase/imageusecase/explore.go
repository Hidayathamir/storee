package imageusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

func (u *ImageUsecaseImpl) Explore(ctx context.Context, req dto.ExploreRequest) (dto.ExploreResponse, error) {
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ExploreResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Explore")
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
	err = u.ImageSearch.SearchImages(ctx, &imageList, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.ExploreResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).Explore")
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

// liveImages drops documents whose image row is already soft-deleted. The index is
// the read model for Explore and SearchImages, so a document can outlive its row
// when a de-index failed or a re-index raced the delete; the flag carried in the
// document is therefore checked on the way out too.
func liveImages(imageList entity.ImageList) entity.ImageList {
	live := imageList[:0]
	for _, image := range imageList {
		if image.DeletedAt.Valid {
			continue
		}
		live = append(live, image)
	}
	return live
}
