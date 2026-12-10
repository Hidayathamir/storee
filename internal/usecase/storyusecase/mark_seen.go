package storyusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

// MarkSeen records that the caller has seen the story. It is idempotent
// because a view is unique per (story, viewer), and a no-op for the author,
// who never appears in their own viewer list.
func (u *StoryUsecaseImpl) MarkSeen(ctx context.Context, req dto.MarkStorySeenRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}

	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil {
		err := errors.New("unauthenticated")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}

	story := entity.Story{}
	err = u.StoryRepository.FindByID(ctx, u.DB, &story, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}

	// Checked before expiry so the author's call is a no-op even for their own
	// expired story.
	if story.UserID == userAuth.ID {
		return nil
	}

	// A viewer cannot reach an expired story through any listing, so marking one
	// seen is a miss rather than a validation error.
	if !story.ExpiresAt.After(time.Now()) {
		err := errors.New("story is no longer active")
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}

	storyView := entity.StoryView{
		StoryID:      story.ID,
		ViewerUserID: userAuth.ID,
	}
	_, err = u.StoryViewRepository.CreateIfAbsent(ctx, u.DB, &storyView)
	if err != nil {
		return errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).MarkSeen")
	}
	return nil
}
