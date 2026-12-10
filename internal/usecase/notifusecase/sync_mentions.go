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

// SyncMentions makes the mention notification set for one source match the
// resolved user ids: new targets are inserted (once per actor/source) and
// targets no longer mentioned are removed. Removal is scoped to the source and
// to type=mention, so unrelated notifications are never touched.
func (u *NotifUsecaseImpl) SyncMentions(ctx context.Context, req dto.SyncNotificationMentionsRequest) error {
	switch req.SourceType {
	case entity.NotificationSourceImage, entity.NotificationSourceComment:
	default:
		err := errors.New("unknown mention source type")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
	}

	desired := mentionedUserIDs(req.UserIDs, req.ActorID)

	existing, err := u.NotificationRepository.FindMentionedUserIDsBySource(ctx, u.DB, req.SourceType, req.SourceID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
	}

	err = u.NotificationRepository.DeleteMentionsExceptUsers(ctx, u.DB, req.SourceType, req.SourceID, desired)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
	}

	toAdd := difference(desired, existing)
	if len(toAdd) == 0 {
		return nil
	}

	actor := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &actor, req.ActorID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
	}

	for _, userID := range toAdd {
		notification := entity.Notification{
			UserID:     userID,
			ActorID:    req.ActorID,
			Type:       entity.NotificationTypeMention,
			ImageID:    req.ImageID,
			SourceType: req.SourceType,
			SourceID:   req.SourceID,
		}
		inserted, err := u.NotificationRepository.CreateMentionIfAbsent(ctx, u.DB, &notification)
		if err != nil {
			return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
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
			return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
		}
		logkit.Logger.WithContext(ctx).WithField("notification", res).Debug("mention notification published")
	}

	return nil
}

// mentionedUserIDs drops empty, self and repeated targets while keeping the
// first-seen order.
func mentionedUserIDs(userIDs []int64, actorID int64) []int64 {
	result := make([]int64, 0, len(userIDs))
	seen := make(map[int64]struct{}, len(userIDs))
	for _, userID := range userIDs {
		if userID == 0 || userID == actorID {
			continue
		}
		if _, exists := seen[userID]; exists {
			continue
		}
		seen[userID] = struct{}{}
		result = append(result, userID)
	}
	return result
}

// difference returns the values in want that are not present in have.
func difference(want []int64, have []int64) []int64 {
	haveSet := make(map[int64]struct{}, len(have))
	for _, value := range have {
		haveSet[value] = struct{}{}
	}

	result := make([]int64, 0, len(want))
	for _, value := range want {
		if _, exists := haveSet[value]; exists {
			continue
		}
		result = append(result, value)
	}
	return result
}
