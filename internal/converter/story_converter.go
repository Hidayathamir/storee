package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityStoryToDtoStoryResponse(story entity.Story, res *dto.StoryResponse) {
	res.ID = story.ID
	res.UserID = story.UserID
	res.ImageURL = story.ImageURL
	res.CreatedAt = story.CreatedAt
	res.ExpiresAt = story.ExpiresAt
}

func EntityStoryListToDtoStoryResponseList(storyList entity.StoryList, res *dto.StoryResponseList) {
	for _, story := range storyList {
		storyRes := dto.StoryResponse{}
		EntityStoryToDtoStoryResponse(story, &storyRes)
		*res = append(*res, storyRes)
	}
}

func EntityStoryViewerListToDtoStoryViewerResponseList(storyViewerList entity.StoryViewerList, res *dto.StoryViewerResponseList) {
	for _, viewer := range storyViewerList {
		*res = append(*res, dto.StoryViewerResponse{
			UserID:    viewer.UserID,
			Username:  viewer.Username,
			Name:      viewer.Name,
			AvatarURL: viewer.AvatarURL,
			SeenAt:    viewer.SeenAt,
		})
	}
}
