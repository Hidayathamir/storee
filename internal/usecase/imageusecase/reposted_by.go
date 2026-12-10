package imageusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

// findRepostedByUsers loads the users behind the repost rows so reposted_by can
// be filled in. Own posts (no repost) contribute no ids and skip the query.
func (u *ImageUsecaseImpl) findRepostedByUsers(ctx context.Context, activityList entity.ImageActivityList) (map[int64]entity.User, error) {
	userIDs := []int64{}
	seen := map[int64]bool{}
	for _, activity := range activityList {
		if activity.RepostID == 0 || seen[activity.RepostedByUserID] {
			continue
		}
		seen[activity.RepostedByUserID] = true
		userIDs = append(userIDs, activity.RepostedByUserID)
	}

	usersByID := make(map[int64]entity.User, len(userIDs))
	if len(userIDs) == 0 {
		return usersByID, nil
	}

	userList := entity.UserList{}
	err := u.UserRepository.FindByIDs(ctx, u.DB, &userList, userIDs)
	if err != nil {
		return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findRepostedByUsers")
	}
	for _, user := range userList {
		usersByID[user.ID] = user
	}
	return usersByID, nil
}
