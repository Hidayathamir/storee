package imageusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_Comment_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
		ImageProducer:     ImageProducer,
	}

	req := &dto.CommentImageRequest{
		ImageID: 100,
		Comment: "nice pic",
	}

	CommentRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Comment) error {
		return nil
	}

	ImageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		return nil
	}
	ImageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Comment(ctx, *req)

	require.Nil(t, err)
}

func TestImageUsecaseImpl_Comment_Success_Reply(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
		ImageProducer:     ImageProducer,
	}

	parentID := int64(7)
	req := &dto.CommentImageRequest{
		ImageID:         100,
		Comment:         "a reply",
		ParentCommentID: &parentID,
	}

	CommentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		require.Equal(t, int64(7), id)
		*comment = entity.Comment{ID: 7, ImageID: 100}
		return nil
	}
	var created *entity.Comment
	CommentRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Comment) error {
		created = entityMoqParam
		return nil
	}
	ImageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		return nil
	}
	ImageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Comment(ctx, *req)

	require.Nil(t, err)
	require.NotNil(t, created)
	require.NotNil(t, created.ParentCommentID)
	require.Equal(t, int64(7), *created.ParentCommentID)
}

func TestImageUsecaseImpl_Comment_Fail_ParentNotTopLevel(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
	}

	grandParentID := int64(3)
	parentID := int64(7)
	req := &dto.CommentImageRequest{
		ImageID:         100,
		Comment:         "nested reply",
		ParentCommentID: &parentID,
	}

	CommentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 7, ImageID: 100, ParentCommentID: &grandParentID}
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.NotNil(t, err)
	require.Equal(t, 400, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_Comment_Fail_ParentDifferentImage(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
	}

	parentID := int64(7)
	req := &dto.CommentImageRequest{
		ImageID:         100,
		Comment:         "reply elsewhere",
		ParentCommentID: &parentID,
	}

	CommentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 7, ImageID: 999}
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.NotNil(t, err)
	require.Equal(t, 404, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_Comment_Fail_ParentNotFound(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
	}

	parentID := int64(7)
	req := &dto.CommentImageRequest{
		ImageID:         100,
		Comment:         "reply to missing",
		ParentCommentID: &parentID,
	}

	CommentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_Comment_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB: gormDB,
	}

	req := &dto.CommentImageRequest{} // invalid

	err := u.Comment(context.Background(), *req)

	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_Comment_Fail_Create(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
	}

	req := &dto.CommentImageRequest{
		ImageID: 100,
		Comment: "nice pic",
	}

	CommentRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Comment) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_Comment_Fail_Send(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	CommentRepository := &mock.CommentRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: CommentRepository,
		ImageProducer:     ImageProducer,
	}

	req := &dto.CommentImageRequest{
		ImageID: 100,
		Comment: "nice pic",
	}

	CommentRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Comment) error {
		return nil
	}

	ImageProducer.SendImageCommentedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageCommentedEvent) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Comment(ctx, *req)

	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}
