package hashtagusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/hashtagusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestHashtagUsecaseImpl_GetImagesByTag_Success(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	var gotName string
	hashtagRepository.FindByNameFunc = func(ctx context.Context, db *gorm.DB, hashtag *entity.Hashtag, name string) error {
		gotName = name
		hashtag.ID = 3
		return nil
	}

	newest := time.Now()
	older := newest.Add(-time.Hour)

	var gotHashtagID int64
	var gotLimit int
	hashtagRepository.FindImagesByHashtagIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, hashtagID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		gotHashtagID = hashtagID
		gotLimit = limit
		*imageList = entity.ImageList{
			{ID: 20, Caption: "first", CreatedAt: newest},
			{ID: 10, Caption: "second", CreatedAt: older},
		}
		return nil
	}

	res, err := u.GetImagesByTag(context.Background(), dto.HashtagImagesRequest{
		Tag:  "#Travel",
		Page: dto.PageRequest{Limit: 1},
	})

	require.Nil(t, err)
	require.Equal(t, "travel", gotName)
	require.Equal(t, int64(3), gotHashtagID)
	// one extra row is fetched to detect the next page.
	require.Equal(t, 2, gotLimit)
	require.Equal(t, "travel", res.Tag)
	require.Len(t, res.Data, 1)
	require.Equal(t, int64(20), res.Data[0].ID)
	require.NotEmpty(t, res.NextCursor)
}

func TestHashtagUsecaseImpl_GetImagesByTag_LastPage(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	hashtagRepository.FindByNameFunc = func(ctx context.Context, db *gorm.DB, hashtag *entity.Hashtag, name string) error {
		hashtag.ID = 3
		return nil
	}
	hashtagRepository.FindImagesByHashtagIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, hashtagID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*imageList = entity.ImageList{{ID: 20, CreatedAt: time.Now()}}
		return nil
	}

	res, err := u.GetImagesByTag(context.Background(), dto.HashtagImagesRequest{
		Tag:  "travel",
		Page: dto.PageRequest{Limit: 5},
	})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.Empty(t, res.NextCursor)
}

func TestHashtagUsecaseImpl_GetImagesByTag_Fail_InvalidTag(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	res, err := u.GetImagesByTag(context.Background(), dto.HashtagImagesRequest{Tag: "123"})

	require.NotNil(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.Empty(t, res.Data)
	require.Empty(t, hashtagRepository.FindByNameCalls())
}

func TestHashtagUsecaseImpl_GetImagesByTag_Fail_UnknownTag(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	hashtagRepository.FindByNameFunc = func(ctx context.Context, db *gorm.DB, hashtag *entity.Hashtag, name string) error {
		return notFound
	}

	res, err := u.GetImagesByTag(context.Background(), dto.HashtagImagesRequest{Tag: "ghosttag"})

	require.ErrorIs(t, err, notFound)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.Empty(t, res.Data)
	require.Empty(t, hashtagRepository.FindImagesByHashtagIDCalls())
}

func TestHashtagUsecaseImpl_GetImagesByTag_Fail_InvalidCursor(t *testing.T) {
	hashtagRepository := &mock.HashtagRepositoryMock{}

	u := &hashtagusecase.HashtagUsecaseImpl{
		HashtagRepository: hashtagRepository,
	}

	res, err := u.GetImagesByTag(context.Background(), dto.HashtagImagesRequest{
		Tag:  "travel",
		Page: dto.PageRequest{Cursor: "not-a-cursor!!"},
	})

	require.NotNil(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.Empty(t, res.Data)
}
