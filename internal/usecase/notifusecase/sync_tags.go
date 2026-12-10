package notifusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
)

// SyncTags makes the tag notification set for an image match the resolved
// user ids: newly tagged users get one notification and users no longer tagged
// lose theirs. An empty set clears the image's tag notifications, which is how
// a delete path removes them.
func (u *NotifUsecaseImpl) SyncTags(ctx context.Context, req dto.SyncNotificationTagsRequest) error {
	if req.ImageID <= 0 {
		err := errors.New("image id is required")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
	}

	desired := mentionedUserIDs(req.UserIDs, req.ActorID)

	existing, err := u.NotificationRepository.FindTaggedUserIDsByImageID(ctx, u.DB, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
	}

	err = u.NotificationRepository.DeleteTagsExceptUsers(ctx, u.DB, req.ImageID, desired)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
	}

	toAdd := difference(desired, existing)
	if len(toAdd) == 0 {
		return nil
	}

	actor := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &actor, req.ActorID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
	}

	for _, userID := range toAdd {
		notification := entity.Notification{
			UserID:  userID,
			ActorID: req.ActorID,
			Type:    entity.NotificationTypeTag,
			ImageID: req.ImageID,
		}
		inserted, err := u.NotificationRepository.CreateTagIfAbsent(ctx, u.DB, &notification)
		if err != nil {
			return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
		}
		if !inserted {
			continue
		}

		res := dto.NotificationResponse{
			ID:        notification.ID,
			ActorID:   notification.ActorID,
			ActorName: actor.Name,
			Type:      notification.Type,
			ImageID:   notification.ImageID,
			IsRead:    notification.IsRead,
			CreatedAt: notification.CreatedAt,
		}
		err = u.NotificationPublisher.Publish(ctx, notification.UserID, res)
		if err != nil {
			return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
		}
		logkit.Logger.WithContext(ctx).WithField("notification", res).Debug("tag notification published")
	}

	return nil
}
