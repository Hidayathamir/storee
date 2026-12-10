package storyusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

func (u *StoryUsecaseImpl) List(ctx context.Context) (dto.StoriesResponse, error) {
	userAuth := ctxuserauth.Get(ctx)
	if userAuth == nil {
		return u.groupByUser(ctx, entity.StoryList{})
	}

	storyList := entity.StoryList{}
	err := u.StoryRepository.FindActiveFeedByFollowerID(ctx, u.DB, &storyList, userAuth.ID, time.Now())
	if err != nil {
		return dto.StoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).List")
	}

	return u.groupByUser(ctx, storyList)
}

// groupByUser collapses the flat, newest-first story list into one group per
// author while preserving that order, so the most recently posting author is
// first in the tray.
func (u *StoryUsecaseImpl) groupByUser(ctx context.Context, storyList entity.StoryList) (dto.StoriesResponse, error) {
	res := dto.StoriesResponse{Groups: dto.StoryGroupList{}}
	if len(storyList) == 0 {
		return res, nil
	}

	seen, err := u.seenStoryIDs(ctx, ctxuserauth.Get(ctx), storyList)
	if err != nil {
		return dto.StoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).groupByUser")
	}

	userIDs := []int64{}
	seenUserID := map[int64]struct{}{}
	for _, story := range storyList {
		if _, ok := seenUserID[story.UserID]; ok {
			continue
		}
		seenUserID[story.UserID] = struct{}{}
		userIDs = append(userIDs, story.UserID)
	}

	userList := entity.UserList{}
	err = u.UserRepository.FindByIDs(ctx, u.DB, &userList, userIDs)
	if err != nil {
		return dto.StoriesResponse{}, errkit.AddFuncName(err, "storyusecase.(*StoryUsecaseImpl).groupByUser")
	}

	usernameByID := map[int64]string{}
	for _, user := range userList {
		usernameByID[user.ID] = user.Username
	}

	groupIndexByID := map[int64]int{}
	for _, story := range storyList {
		groupIndex, ok := groupIndexByID[story.UserID]
		if !ok {
			res.Groups = append(res.Groups, dto.StoryGroup{
				UserID:   story.UserID,
				Username: usernameByID[story.UserID],
			})
			groupIndex = len(res.Groups) - 1
			groupIndexByID[story.UserID] = groupIndex
		}

		storyRes := dto.StoryResponse{}
		converter.EntityStoryToDtoStoryResponse(story, &storyRes)
		_, storyRes.Seen = seen[story.ID]
		res.Groups[groupIndex].Stories = append(res.Groups[groupIndex].Stories, storyRes)
	}

	return res, nil
}
