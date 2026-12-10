package imageusecase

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

func (u *ImageUsecaseImpl) GetFeed(ctx context.Context, req dto.FeedRequest) (dto.FeedResponse, error) {
	userAuth := ctxuserauth.Get(ctx)

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FeedResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetFeed")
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
	err = u.RepostRepository.FindImagesByFollowerID(ctx, u.DB, &activityList, userAuth.ID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.FeedResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetFeed")
	}

	hasMore := len(activityList) > limit
	if hasMore {
		activityList = activityList[:limit]
	}

	usersByID, err := u.findRepostedByUsers(ctx, activityList)
	if err != nil {
		return dto.FeedResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetFeed")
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
