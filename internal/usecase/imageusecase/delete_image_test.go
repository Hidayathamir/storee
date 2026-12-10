package imageusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_DeleteImage_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}
	imageSearch := &imageSearchFake{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		ImageRepository:    imageRepository,
		ImageTagRepository: imageTagRepository,
		ImageProducer:      imageProducer,
		ImageSearch:        imageSearch,
		NotifUsecase: &mock.NotifUsecaseMock{
			SyncTagsFunc: func(ctx context.Context, req dto.SyncNotificationTagsRequest) error {
				require.Equal(t, int64(5), req.ImageID)
				require.Empty(t, req.UserIDs)
				return nil
			},
		},
		HashtagUsecase: &mock.HashtagUsecaseMock{
			RemoveImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.RemoveImageHashtagsRequest) error {
				require.Equal(t, int64(5), req.ImageID)
				return nil
			},
		},
	}

	imageTagRepository.DeleteByImageIDFunc = func(ctx context.Context, db *gorm.DB, imageID int64) error {
		require.Equal(t, int64(5), imageID)
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(5), id)
		*image = entity.Image{ID: 5, UserID: 7, URL: "http://localhost:9100/image/user/123_file.jpg"}
		return nil
	}
	var deletedID int64
	imageRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image) error {
		deletedID = image.ID
		return nil
	}
	var producedURL string
	imageProducer.SendImageDeletedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageDeletedEvent) error {
		producedURL = event.URL
		return nil
	}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.Nil(t, err)
	require.Equal(t, int64(5), deletedID)
	require.Equal(t, "http://localhost:9100/image/user/123_file.jpg", producedURL)
	require.Equal(t, []int64{5}, imageSearch.deletedIDs)
	require.Len(t, imageProducer.SendImageDeletedCalls(), 1)
}

func TestImageUsecaseImpl_DeleteImage_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: &mock.ImageRepositoryMock{},
	}

	err := u.DeleteImage(context.Background(), dto.DeleteImageRequest{ID: 0})

	require.NotNil(t, err)
}

func TestImageUsecaseImpl_DeleteImage_Fail_NotOwner(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 99}
		return nil
	}

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.NotNil(t, err)
	require.Equal(t, 403, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_DeleteImage_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.ErrorIs(t, err, assert.AnError)
}

// imageSearchFake stands in for the search backend. The mock has no de-index
// method, and the delete path needs one, so the capability is provided here
// instead of in the generated mock.
type imageSearchFake struct {
	deletedIDs []int64
	deleteErr  error
}

func (f *imageSearchFake) IndexImage(ctx context.Context, document *dto.ImageDocument) error {
	return nil
}

func (f *imageSearchFake) SearchImages(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	return nil
}

func (f *imageSearchFake) SearchImagesByCaption(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	return nil
}

func (f *imageSearchFake) DeleteImage(ctx context.Context, id int64) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deletedIDs = append(f.deletedIDs, id)
	return nil
}

func TestImageUsecaseImpl_DeleteImage_Fail_SearchUnsupported(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     &mock.ImageSearchMock{},
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 7}
		return nil
	}

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.Error(t, err)
}

func TestImageUsecaseImpl_DeleteImage_Fail_DeIndexKeepsRow(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageSearch := &imageSearchFake{deleteErr: assert.AnError}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageSearch:     imageSearch,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 7}
		return nil
	}
	imageRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image) error {
		t.Error("the row must not be deleted when de-indexing fails")
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.DeleteImage(ctx, dto.DeleteImageRequest{ID: 5})

	require.ErrorIs(t, err, assert.AnError)
}
