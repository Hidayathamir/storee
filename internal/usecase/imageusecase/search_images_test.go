package imageusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_SearchImages_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	imageSearch.SearchImagesByCaptionFunc = func(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, "coffee", query)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*imageList = entity.ImageList{
			{ID: 30, UserID: 1, Caption: "coffee beans", CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, UserID: 2, Caption: "coffee cup", CreatedAt: base.Add(1 * time.Hour)},
		}
		return nil
	}

	res, err := u.SearchImages(context.Background(), dto.SearchImagesRequest{Query: "coffee"})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_SearchImages_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	imageSearch.SearchImagesByCaptionFunc = func(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*imageList = entity.ImageList{
			{ID: 3, UserID: 1, CreatedAt: base.Add(-time.Hour)},
			{ID: 2, UserID: 1, CreatedAt: base.Add(-2 * time.Hour)},
			{ID: 1, UserID: 1, CreatedAt: base.Add(-3 * time.Hour)},
		}
		return nil
	}

	req := dto.SearchImagesRequest{Query: "coffee", Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.SearchImages(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_SearchImages_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	req := dto.SearchImagesRequest{Query: "coffee", Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.SearchImages(context.Background(), req)

	require.Equal(t, dto.SearchImagesResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_SearchImages_Fail_Search(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	imageSearch.SearchImagesByCaptionFunc = func(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.SearchImages(context.Background(), dto.SearchImagesRequest{Query: "coffee"})

	require.Equal(t, dto.SearchImagesResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_SearchImages_SkipsSoftDeletedDocuments(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageSearch := &mock.ImageSearchMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:          gormDB,
		ImageSearch: imageSearch,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	imageSearch.SearchImagesByCaptionFunc = func(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*imageList = entity.ImageList{
			{ID: 20, UserID: 2, Caption: "coffee cup", CreatedAt: base.Add(time.Hour), DeletedAt: gorm.DeletedAt{Time: base, Valid: true}},
			{ID: 30, UserID: 1, Caption: "coffee beans", CreatedAt: base.Add(2 * time.Hour)},
		}
		return nil
	}

	res, err := u.SearchImages(context.Background(), dto.SearchImagesRequest{Query: "coffee"})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.Equal(t, int64(30), res.Data[0].ID)
}
