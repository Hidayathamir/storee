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
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_UpdateImageComment_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
		ImageProducer:     imageProducer,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		require.Equal(t, int64(30), id)
		*comment = entity.Comment{ID: 30, UserID: 1, ImageID: 100}
		return nil
	}

	var updatedText string
	commentRepository.UpdateCommentByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, text string) error {
		require.Equal(t, int64(30), id)
		updatedText = text
		return nil
	}

	var mentionEvent *dto.MentionSyncEvent
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		mentionEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.UpdateImageComment(ctx, dto.UpdateImageCommentRequest{
		ImageID:   100,
		CommentID: 30,
		Comment:   "edited, thanks @bob",
	})

	require.Nil(t, err)
	require.Equal(t, "edited, thanks @bob", updatedText)
	require.NotNil(t, mentionEvent)
	require.Equal(t, entity.NotificationSourceComment, mentionEvent.SourceType)
	require.Equal(t, int64(30), mentionEvent.SourceID)
}

func TestImageUsecaseImpl_UpdateImageComment_Fail_NotOwner(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 30, UserID: 2, ImageID: 100}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	err := u.UpdateImageComment(ctx, dto.UpdateImageCommentRequest{
		ImageID:   100,
		CommentID: 30,
		Comment:   "edited",
	})

	require.NotNil(t, err)
	require.Equal(t, 403, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_UpdateImageComment_Fail_CommentNotOnImage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: 30, UserID: 1, ImageID: 999}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	err := u.UpdateImageComment(ctx, dto.UpdateImageCommentRequest{
		ImageID:   100,
		CommentID: 30,
		Comment:   "edited",
	})

	require.NotNil(t, err)
	require.Equal(t, 404, errkit.GetHTTPError(err).HTTPCode)
}
