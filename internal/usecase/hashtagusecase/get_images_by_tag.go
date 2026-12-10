package hashtagusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/hashtag"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

// GetImagesByTag returns the newest images carrying one hashtag. An unknown tag
// is a 404 rather than an empty page, so a client can tell a typo from a tag
// that simply has no posts yet.
func (u *HashtagUsecaseImpl) GetImagesByTag(ctx context.Context, req dto.HashtagImagesRequest) (dto.HashtagImagesResponse, error) {
	tagName, ok := hashtag.Normalize(req.Tag)
	if !ok {
		err := errors.New("invalid hashtag")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}
	req.Tag = tagName

	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	hashtagRow := entity.Hashtag{}
	err = u.HashtagRepository.FindByName(ctx, u.DB, &hashtagRow, req.Tag)
	if err != nil {
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	imageList := entity.ImageList{}
	err = u.HashtagRepository.FindImagesByHashtagID(ctx, u.DB, &imageList, hashtagRow.ID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.HashtagImagesResponse{}, errkit.AddFuncName(err, "hashtagusecase.(*HashtagUsecaseImpl).GetImagesByTag")
	}

	hasMore := len(imageList) > limit
	if hasMore {
		imageList = imageList[:limit]
	}

	var lastCreatedAt time.Time
	var lastID int64
	if len(imageList) > 0 {
		last := imageList[len(imageList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	res := dto.HashtagImagesResponse{}
	converter.EntityImageListToDtoHashtagImagesResponse(imageList, req.Tag, hasMore, lastCreatedAt, lastID, &res)

	return res, nil
}
