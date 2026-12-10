package imageusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

// replaceImageTags rewrites the image's tag rows, dropping ids that do not
// belong to an existing user. It returns the user ids that were actually
// stored so the caller can sync tag notifications to the same set.
func (u *ImageUsecaseImpl) replaceImageTags(ctx context.Context, db *gorm.DB, imageID int64, tags dto.ImageTagInputList) ([]int64, error) {
	if len(tags) == 0 {
		err := u.ImageTagRepository.ReplaceImageTags(ctx, db, imageID, nil)
		if err != nil {
			return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).replaceImageTags")
		}
		return nil, nil
	}

	userIDs := make([]int64, 0, len(tags))
	for _, tag := range tags {
		userIDs = append(userIDs, tag.UserID)
	}

	users := entity.UserList{}
	err := u.UserRepository.FindByIDs(ctx, db, &users, userIDs)
	if err != nil {
		return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).replaceImageTags")
	}
	existing := make(map[int64]struct{}, len(users))
	for i := range users {
		existing[users[i].ID] = struct{}{}
	}

	tagList := make(entity.ImageTagList, 0, len(tags))
	storedUserIDs := make([]int64, 0, len(tags))
	for _, tag := range tags {
		if _, ok := existing[tag.UserID]; !ok {
			continue
		}
		tagList = append(tagList, entity.ImageTag{
			ImageID:      imageID,
			TaggedUserID: tag.UserID,
			X:            tag.X,
			Y:            tag.Y,
		})
		storedUserIDs = append(storedUserIDs, tag.UserID)
	}

	err = u.ImageTagRepository.ReplaceImageTags(ctx, db, imageID, tagList)
	if err != nil {
		return nil, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).replaceImageTags")
	}

	return storedUserIDs, nil
}

// imageTagsFromRequest merges the two accepted input shapes. The richer "tags"
// form wins when the same user appears in both.
func imageTagsFromRequest(taggedUserIDs []int64, tags dto.ImageTagInputList) dto.ImageTagInputList {
	merged := make(dto.ImageTagInputList, 0, len(taggedUserIDs)+len(tags))
	seen := make(map[int64]struct{}, len(taggedUserIDs)+len(tags))

	appendTag := func(tag dto.ImageTagInput) {
		if tag.UserID <= 0 {
			return
		}
		if _, ok := seen[tag.UserID]; ok {
			return
		}
		seen[tag.UserID] = struct{}{}
		merged = append(merged, tag)
	}

	for _, tag := range tags {
		appendTag(tag)
	}
	for _, userID := range taggedUserIDs {
		appendTag(dto.ImageTagInput{UserID: userID})
	}

	return merged
}

func (u *ImageUsecaseImpl) syncTagNotifications(ctx context.Context, imageID int64, actorID int64, userIDs []int64) error {
	req := dto.SyncNotificationTagsRequest{
		ImageID: imageID,
		ActorID: actorID,
		UserIDs: userIDs,
	}
	err := u.NotifUsecase.SyncTags(ctx, req)
	if err != nil {
		return errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).syncTagNotifications")
	}
	return nil
}

func (u *ImageUsecaseImpl) findTaggedUsers(ctx context.Context, imageID int64) (dto.TaggedUserResponseList, error) {
	res := dto.TaggedUserResponseList{}

	tagList := entity.ImageTagList{}
	err := u.ImageTagRepository.FindByImageID(ctx, u.DB, &tagList, imageID)
	if err != nil {
		return res, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findTaggedUsers")
	}
	if len(tagList) == 0 {
		return res, nil
	}

	userIDs := make([]int64, 0, len(tagList))
	for i := range tagList {
		userIDs = append(userIDs, tagList[i].TaggedUserID)
	}

	users := entity.UserList{}
	err = u.UserRepository.FindByIDs(ctx, u.DB, &users, userIDs)
	if err != nil {
		return res, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).findTaggedUsers")
	}

	converter.EntityImageTagListAndUserListToDtoTaggedUserResponseList(tagList, users, &res)

	return res, nil
}

func (u *ImageUsecaseImpl) GetTaggedImages(ctx context.Context, req dto.TaggedImagesRequest) (dto.TaggedImagesResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.TaggedImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetTaggedImages")
	}

	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.TaggedImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetTaggedImages")
	}

	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}

	// Only an existing user has tagged photos; an unknown id is a 404, not an
	// empty page.
	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.UserID)
	if err != nil {
		return dto.TaggedImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetTaggedImages")
	}

	limit := req.Page.NormalizedLimit()

	imageList := entity.ImageList{}
	err = u.ImageTagRepository.FindImagesByTaggedUserID(ctx, u.DB, &imageList, req.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.TaggedImagesResponse{}, errkit.AddFuncName(err, "imageusecase.(*ImageUsecaseImpl).GetTaggedImages")
	}

	hasMore := len(imageList) > limit
	if hasMore {
		imageList = imageList[:limit]
	}

	res := dto.ImageResponseList{}
	converter.EntityImageListToDtoImageResponseList(imageList, &res)

	var lastCreatedAt time.Time
	var lastID int64
	if len(imageList) > 0 {
		last := imageList[len(imageList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}

	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}
