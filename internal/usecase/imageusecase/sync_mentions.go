package imageusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/mention"
	"gorm.io/gorm"
)

// SyncMentions rebuilds the mention notifications for one image caption or
// comment. The text is re-read from the database so an edit replaces the old
// set and a delete (row gone) clears it, even if events arrive out of order.
func (u *ImageUsecaseImpl) SyncMentions(ctx context.Context, req dto.SyncMentionsRequest) error {
	var text string
	var imageID int64
	var actorID int64

	switch req.SourceType {
	case entity.NotificationSourceImage:
		image := entity.Image{}
		err := u.ImageRepository.FindByID(ctx, u.DB, &image, req.SourceID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return u.syncResolvedMentions(ctx, req, 0, 0, nil)
			}
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncMentions")
		}
		text, imageID, actorID = image.Caption, image.ID, image.UserID
	case entity.NotificationSourceComment:
		comment := entity.Comment{}
		err := u.CommentRepository.FindByID(ctx, u.DB, &comment, req.SourceID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return u.syncResolvedMentions(ctx, req, 0, 0, nil)
			}
			return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncMentions")
		}
		text, imageID, actorID = comment.Comment, comment.ImageID, comment.UserID
	default:
		err := errors.New("unknown mention source type")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncMentions")
	}

	userIDs, err := u.resolveMentionedUserIDs(ctx, mention.Extract(text))
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).SyncMentions")
	}

	return u.syncResolvedMentions(ctx, req, imageID, actorID, userIDs)
}

// resolveMentionedUserIDs keeps only handles that belong to an existing user.
// Unknown handles are ignored rather than surfacing an error.
func (u *ImageUsecaseImpl) resolveMentionedUserIDs(ctx context.Context, usernames []string) ([]int64, error) {
	if len(usernames) == 0 {
		return nil, nil
	}

	users := entity.UserList{}
	err := u.UserRepository.FindByUsernames(ctx, u.DB, &users, usernames)
	if err != nil {
		return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).resolveMentionedUserIDs")
	}

	userIDs := make([]int64, 0, len(users))
	for i := range users {
		userIDs = append(userIDs, users[i].ID)
	}
	return userIDs, nil
}

func (u *ImageUsecaseImpl) syncResolvedMentions(ctx context.Context, req dto.SyncMentionsRequest, imageID int64, actorID int64, userIDs []int64) error {
	syncReq := dto.SyncNotificationMentionsRequest{
		SourceType: req.SourceType,
		SourceID:   req.SourceID,
		ActorID:    actorID,
		ImageID:    imageID,
		UserIDs:    userIDs,
	}
	err := u.NotifUsecase.SyncMentions(ctx, syncReq)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).syncResolvedMentions")
	}
	return nil
}

func (u *ImageUsecaseImpl) sendMentionSync(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) error {
	event := dto.MentionSyncEvent{SourceType: sourceType, SourceID: sourceID}
	err := u.ImageProducer.SendMentionSync(ctx, db, &event)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).sendMentionSync")
	}
	return nil
}
