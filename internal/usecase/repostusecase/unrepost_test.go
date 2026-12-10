package repostusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/repostusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRepostUsecaseImpl_Unrepost_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 3})

	var gotUserID int64
	var gotImageID int64
	repostRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		gotUserID = userID
		gotImageID = imageID
		return 1, nil
	}

	err := u.Unrepost(ctx, dto.UnrepostImageRequest{ImageID: 100})

	require.Nil(t, err)
	require.Equal(t, int64(3), gotUserID)
	require.Equal(t, int64(100), gotImageID)
}

func TestRepostUsecaseImpl_Unrepost_Success_NotReposted(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 3})

	repostRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 0, nil
	}

	err := u.Unrepost(ctx, dto.UnrepostImageRequest{ImageID: 100})

	require.Nil(t, err)
}

func TestRepostUsecaseImpl_Unrepost_Fail_InvalidRequest(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &repostusecase.RepostUsecaseImpl{DB: gormDB}

	err := u.Unrepost(context.Background(), dto.UnrepostImageRequest{})

	require.Error(t, err)
}

func TestRepostUsecaseImpl_Unrepost_Fail_Repository(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 3})

	repostRepository.DeleteByUserIDAndImageIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
		return 0, assert.AnError
	}

	err := u.Unrepost(ctx, dto.UnrepostImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}
