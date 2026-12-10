package storyusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

// GetViewers lists who has seen the story, newest view first. Only the author
// may read it, so it stays available for stories that already expired —
// expiry hides a story from viewers, not its stats from its owner.
func (u *StoryUsecaseImpl) GetViewers(ctx context.Context, req dto.StoryViewersRequest) (dto.StoryViewersResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil {
		err := errors.New("unauthenticated")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	story := entity.Story{}
	err = u.StoryRepository.FindByID(ctx, u.DB, &story, req.StoryID)
	if err != nil {
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}
	if story.UserID != userAuth.ID {
		err := errors.New("only the owner may list viewers of this story")
		err = errkit.SetCode(err, http.StatusForbidden)
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	limit := req.Page.NormalizedLimit()
	storyViewerList := entity.StoryViewerList{}
	err = u.StoryViewRepository.FindViewersByStoryID(ctx, u.DB, &storyViewerList, story.ID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.StoryViewersResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).GetViewers")
	}

	hasMore := len(storyViewerList) > limit
	if hasMore {
		storyViewerList = storyViewerList[:limit]
	}

	res := dto.StoryViewerResponseList{}
	converter.EntityStoryViewerListToDtoStoryViewerResponseList(storyViewerList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(storyViewerList) > 0 {
		last := storyViewerList[len(storyViewerList)-1]
		lastCreatedAt = last.SeenAt
		lastID = last.StoryViewID
	}
	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}
