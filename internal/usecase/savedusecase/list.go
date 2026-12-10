package savedusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

func (u *SavedUsecaseImpl) List(ctx context.Context, req dto.SavedPostsRequest) (dto.SavedPostsResponse, error) {
	userAuth := ctxuserauth.Get(ctx)

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SavedPostsResponse{}, errkit.AddFuncName(err, "savedusecase.(*SavedUsecaseImpl).List")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	savedImageList := entity.SavedImageList{}
	err = u.SavedRepository.FindImagesByUserID(ctx, u.DB, &savedImageList, userAuth.ID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.SavedPostsResponse{}, errkit.AddFuncName(err, "savedusecase.(*SavedUsecaseImpl).List")
	}

	hasMore := len(savedImageList) > limit
	if hasMore {
		savedImageList = savedImageList[:limit]
	}

	res := dto.ImageResponseList{}
	converter.EntitySavedImageListToDtoImageResponseList(savedImageList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(savedImageList) > 0 {
		last := savedImageList[len(savedImageList)-1]
		lastCreatedAt = last.SavedAt
		lastID = last.SavedPostID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}
