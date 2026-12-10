package repostusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

func (u *RepostUsecaseImpl) List(ctx context.Context, req dto.RepostsRequest) (dto.RepostsResponse, error) {
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.RepostsResponse{}, errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).List")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.UserID)
	if err != nil {
		return dto.RepostsResponse{}, errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).List")
	}

	limit := req.Page.NormalizedLimit()

	// fetch one extra row to know whether a further page exists.
	activityList := entity.ImageActivityList{}
	err = u.RepostRepository.FindRepostedImagesByUserID(ctx, u.DB, &activityList, req.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.RepostsResponse{}, errkit.AddFuncName(err, "repostusecase.(*RepostUsecaseImpl).List")
	}

	hasMore := len(activityList) > limit
	if hasMore {
		activityList = activityList[:limit]
	}

	usersByID := map[int64]entity.User{user.ID: user}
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
