package storyusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

// seenStoryIDs returns the ids of the caller's stories that already have a view
// row. The caller's own stories are added without a query: marking your own
// story seen is a no-op, so otherwise they would always look unseen to their
// author.
func (u *StoryUsecaseImpl) seenStoryIDs(ctx context.Context, viewer *dto.UserAuth, storyList entity.StoryList) (map[int64]struct{}, error) {
	seen := make(map[int64]struct{}, len(storyList))
	if viewer == nil || len(storyList) == 0 {
		return seen, nil
	}

	storyIDs := make([]int64, 0, len(storyList))
	for i := range storyList {
		if storyList[i].UserID == viewer.ID {
			seen[storyList[i].ID] = struct{}{}
			continue
		}
		storyIDs = append(storyIDs, storyList[i].ID)
	}
	if len(storyIDs) == 0 {
		return seen, nil
	}

	seenStoryIDs, err := u.StoryViewRepository.FindSeenStoryIDsByViewerID(ctx, u.DB, storyIDs, viewer.ID)
	if err != nil {
		return nil, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).seenStoryIDs")
	}
	for _, storyID := range seenStoryIDs {
		seen[storyID] = struct{}{}
	}
	return seen, nil
}
