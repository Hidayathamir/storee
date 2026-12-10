package hashtagusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/hashtagusecase"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestHashtagUsecaseImpl_SyncImageHashtags_Success(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	var upsertedNames []string
	hashtagRepository.UpsertByNamesFunc = func(ctx context.Context, db *gorm.DB, hashtagList *entity.HashtagList) error {
		for _, hashtag := range *hashtagList {
			upsertedNames = append(upsertedNames, hashtag.Name)
		}
		*hashtagList = entity.HashtagList{{ID: 11, Name: "sunset"}, {ID: 12, Name: "beach"}}
		return nil
	}

	var replacedImageID int64
	var replacedIDs []int64
	hashtagRepository.ReplaceImageHashtagsFunc = func(ctx context.Context, db *gorm.DB, imageID int64, hashtagIDs []int64) error {
		replacedImageID = imageID
		replacedIDs = hashtagIDs
		return nil
	}

	err := u.SyncImageHashtags(context.Background(), nil, dto.SyncImageHashtagsRequest{
		ImageID: 5,
		Caption: "#Sunset at the #Beach #beach #123 #",
	})

	require.Nil(t, err)
	require.Equal(t, []string{"sunset", "beach"}, upsertedNames)
	require.Equal(t, int64(5), replacedImageID)
	require.Equal(t, []int64{11, 12}, replacedIDs)
}

func TestHashtagUsecaseImpl_SyncImageHashtags_NoTagsClearsLinks(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	hashtagRepository.UpsertByNamesFunc = func(ctx context.Context, db *gorm.DB, hashtagList *entity.HashtagList) error {
		require.Empty(t, *hashtagList)
		return nil
	}

	var replacedIDs []int64
	hashtagRepository.ReplaceImageHashtagsFunc = func(ctx context.Context, db *gorm.DB, imageID int64, hashtagIDs []int64) error {
		replacedIDs = hashtagIDs
		return nil
	}

	err := u.SyncImageHashtags(context.Background(), nil, dto.SyncImageHashtagsRequest{
		ImageID: 5,
		Caption: "caption without tags",
	})

	require.Nil(t, err)
	require.Empty(t, replacedIDs)
}

func TestHashtagUsecaseImpl_SyncImageHashtags_Fail_Upsert(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	hashtagRepository.UpsertByNamesFunc = func(ctx context.Context, db *gorm.DB, hashtagList *entity.HashtagList) error {
		return assertAnError
	}

	err := u.SyncImageHashtags(context.Background(), nil, dto.SyncImageHashtagsRequest{
		ImageID: 5,
		Caption: "#sunset",
	})

	require.ErrorIs(t, err, assertAnError)
	require.Empty(t, hashtagRepository.ReplaceImageHashtagsCalls())
}

func TestHashtagUsecaseImpl_RemoveImageHashtags(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	var deletedImageID int64
	hashtagRepository.DeleteImageHashtagsByImageIDFunc = func(ctx context.Context, db *gorm.DB, imageID int64) error {
		deletedImageID = imageID
		return nil
	}

	err := u.RemoveImageHashtags(context.Background(), nil, dto.RemoveImageHashtagsRequest{ImageID: 9})

	require.Nil(t, err)
	require.Equal(t, int64(9), deletedImageID)
}
