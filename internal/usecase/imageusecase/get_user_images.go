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

func (u *ImageUsecaseImpl) GetUserImages(ctx context.Context, req dto.UserImagesRequest) (dto.UserImagesResponse, error) {
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetUserImages")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	activityList := entity.ImageActivityList{}
	err = u.RepostRepository.FindImagesByUserID(ctx, u.DB, &activityList, req.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.UserImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetUserImages")
	}

	hasMore := len(activityList) > limit
	if hasMore {
		activityList = activityList[:limit]
	}

	usersByID, err := u.findRepostedByUsers(ctx, activityList)
	if err != nil {
		return dto.UserImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetUserImages")
	}

	res := dto.ImageResponseList{}
	converter.EntityImageActivityListToDtoImageResponseList(activityList, usersByID, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(activityList) > 0 {
		last := activityList[len(activityList)-1]
		lastCreatedAt = last.ActivityCreatedAt
		lastID = last.ActivityID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}
