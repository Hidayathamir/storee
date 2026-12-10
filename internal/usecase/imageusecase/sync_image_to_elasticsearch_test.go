package imageusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_SyncImageToElasticsearch_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     imageSearch,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(9), id)
		*image = entity.Image{ID: 9, UserID: 1}
		return nil
	}

	var indexed dto.ImageDocument
	imageSearch.IndexImageFunc = func(ctx context.Context, document *dto.ImageDocument) error {
		indexed = *document
		return nil
	}

	err := u.SyncImageToElasticsearch(context.Background(), dto.SyncImageToElasticsearchRequest{ID: 9, Caption: "cap"})

	require.Nil(t, err)
	require.Equal(t, int64(9), indexed.ID)
}

func TestImageUsecaseImpl_SyncImageToElasticsearch_SkipsDeletedImage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     imageSearch,
	}

	// FindByID hides soft-deleted rows, so a deleted image looks like a missing one.
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}

	imageSearch.IndexImageFunc = func(ctx context.Context, document *dto.ImageDocument) error {
		t.Error("a deleted image must not be re-indexed")
		return nil
	}

	err := u.SyncImageToElasticsearch(context.Background(), dto.SyncImageToElasticsearchRequest{ID: 9})

	require.Nil(t, err)
	require.Empty(t, imageSearch.IndexImageCalls())
}

func TestImageUsecaseImpl_SyncImageToElasticsearch_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     &mock.ImageSearchMock{},
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.SyncImageToElasticsearch(context.Background(), dto.SyncImageToElasticsearchRequest{ID: 9})

	require.ErrorIs(t, err, assert.AnError)
}
