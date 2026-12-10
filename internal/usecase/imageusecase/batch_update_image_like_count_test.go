package imageusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  likeRepository,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(100), id)
		// Stored counter drifted to 1 while three active like rows exist.
		image.ID = id
		image.LikeCount = 1
		return nil
	}

	likeRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, likeList *entity.LikeList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), imageID)
		*likeList = entity.LikeList{{ID: 1}, {ID: 2}, {ID: 3}}
		return nil
	}

	incremented := 0
	imageRepository.IncrementLikeCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		incremented++
		require.Equal(t, int64(100), id)
		require.Equal(t, 2, count)
		return nil
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: 10}},
	})

	require.Nil(t, err)
	require.Equal(t, 1, incremented)
}

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Success_AlreadyInSync(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  likeRepository,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		image.LikeCount = 2
		return nil
	}

	likeRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, likeList *entity.LikeList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*likeList = entity.LikeList{{ID: 1}, {ID: 2}}
		return nil
	}

	// Replaying an event for an already-correct counter must not touch the row.
	imageRepository.IncrementLikeCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		t.Fatal("like count should not be incremented when already in sync")
		return nil
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: 1}},
	})

	require.Nil(t, err)
}

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Success_ImageNotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  &mock.LikeRepositoryMock{},
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		err := errors.New("image not found")
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusNotFound), "imageusecase_test.TestImageUsecaseImpl_BatchUpdateImageLikeCount_Success_ImageNotFound")
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: -1}},
	})

	require.Nil(t, err)
}

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  &mock.LikeRepositoryMock{},
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: 1}},
	})

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_BatchUpdateImageLikeCount_Fail_FindByImageID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	likeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		LikeRepository:  likeRepository,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}

	likeRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, likeList *entity.LikeList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	err := u.BatchUpdateImageLikeCount(context.Background(), dto.BatchUpdateImageLikeCountRequest{
		ImageIncreaseLikeCountList: dto.ImageIncreaseLikeCountList{{ImageID: 100, Count: 1}},
	})

	require.ErrorIs(t, err, assert.AnError)
}
