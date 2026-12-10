package converter

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
)

func DtoRepostImageRequestToEntityRepost(ctx context.Context, req dto.RepostImageRequest, repost *entity.Repost) {
	userAuth := ctxuserauth.Get(ctx)
	repost.UserID = userAuth.ID
	repost.ImageID = req.ImageID
}

func EntityImageActivityToDtoImageResponse(activity entity.ImageActivity, res *dto.ImageResponse) {
	EntityImageToDtoImageResponse(activity.Image, res)
	if activity.RepostID > 0 {
		res.RepostedBy = &dto.PublicUserResponse{ID: activity.RepostedByUserID}
	}
}

// EntityImageActivityListToDtoImageResponseList fills reposted_by from the
// users that were fetched for the repost rows; own posts leave it unset.
func EntityImageActivityListToDtoImageResponseList(activityList entity.ImageActivityList, usersByID map[int64]entity.User, res *dto.ImageResponseList) {
	for _, activity := range activityList {
		r := dto.ImageResponse{}
		EntityImageActivityToDtoImageResponse(activity, &r)
		if r.RepostedBy != nil {
			if user, ok := usersByID[activity.RepostedByUserID]; ok {
				repostedBy := dto.PublicUserResponse{}
				EntityUserToDtoPublicUserResponse(user, &repostedBy)
				r.RepostedBy = &repostedBy
			}
		}
		*res = append(*res, r)
	}
}
