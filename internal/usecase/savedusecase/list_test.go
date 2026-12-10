package savedusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/savedusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSavedUsecaseImpl_List_Success(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	now := time.Now()
	var gotUserID int64
	var gotLimit int
	SavedRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		gotUserID = userID
		gotLimit = limit
		*savedImageList = entity.SavedImageList{
			{Image: entity.Image{ID: 12, Caption: "newest"}, SavedPostID: 30, SavedAt: now},
			{Image: entity.Image{ID: 11, Caption: "middle"}, SavedPostID: 20, SavedAt: now.Add(-time.Minute)},
			{Image: entity.Image{ID: 10, Caption: "oldest"}, SavedPostID: 10, SavedAt: now.Add(-2 * time.Minute)},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	res, err := u.List(ctx, dto.SavedPostsRequest{Page: dto.PageRequest{Limit: 2}})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	assert.Equal(t, int64(12), res.Data[0].ID)
	assert.Equal(t, int64(11), res.Data[1].ID)
	assert.NotEmpty(t, res.NextCursor)
	assert.Equal(t, int64(7), gotUserID)
	assert.Equal(t, 3, gotLimit, "the usecase must fetch limit+1 to detect a further page")
}

func TestSavedUsecaseImpl_List_Success_LastPage(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*savedImageList = entity.SavedImageList{
			{Image: entity.Image{ID: 12}, SavedPostID: 30, SavedAt: time.Now()},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	res, err := u.List(ctx, dto.SavedPostsRequest{Page: dto.PageRequest{Limit: 2}})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	assert.Empty(t, res.NextCursor)
}

func TestSavedUsecaseImpl_List_Success_Empty(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	res, err := u.List(ctx, dto.SavedPostsRequest{})

	require.Nil(t, err)
	assert.Empty(t, res.Data)
	assert.Empty(t, res.NextCursor)
}

func TestSavedUsecaseImpl_List_Fail_DecodeCursor(t *testing.T) {
	u := &savedusecase.SavedUsecaseImpl{}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	_, err := u.List(ctx, dto.SavedPostsRequest{Page: dto.PageRequest{Cursor: "not-a-cursor"}})

	require.NotNil(t, err)
}

func TestSavedUsecaseImpl_List_Fail_Find(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
	}

	SavedRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	_, err := u.List(ctx, dto.SavedPostsRequest{})

	require.ErrorIs(t, err, assert.AnError)
}
