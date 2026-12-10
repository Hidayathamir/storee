package imageusecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var errCommentNotFound = errors.New("record not found")

func newCommentLikeUsecase(t *testing.T) (*imageusecase.ImageUsecaseImpl, *mock.CommentRepositoryMock, *mock.CommentLikeRepositoryMock, sqlmock.Sqlmock) {
	t.Helper()
	gormDB, mockDB := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	commentLikeRepository := &mock.CommentLikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                    gormDB,
		CommentRepository:     commentRepository,
		CommentLikeRepository: commentLikeRepository,
	}

	commentLikeRepository.CountByCommentIDsFunc = func(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error) {
		return map[int64]int64{}, nil
	}

	return u, commentRepository, commentLikeRepository, mockDB
}

func ctxWithUser() context.Context {
	return ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})
}

func TestImageUsecaseImpl_LikeComment_Success(t *testing.T) {
	u, commentRepository, commentLikeRepository, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		assert.Equal(t, int64(11), id)
		*comment = entity.Comment{ID: id, ImageID: 100}
		return nil
	}

	created := []entity.CommentLike{}
	commentLikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error {
		created = append(created, *commentLike)
		return nil
	}
	commentLikeRepository.CountByCommentIDsFunc = func(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error) {
		return map[int64]int64{11: 3}, nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	res, err := u.LikeComment(ctxWithUser(), dto.LikeCommentRequest{ImageID: 100, CommentID: 11})

	require.NoError(t, err)
	require.Equal(t, dto.CommentLikeResponse{LikeCount: 3, Liked: true}, res)
	require.Len(t, created, 1)
	require.Equal(t, int64(7), created[0].UserID)
	require.Equal(t, int64(11), created[0].CommentID)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestImageUsecaseImpl_LikeComment_CommentNotFound(t *testing.T) {
	u, commentRepository, commentLikeRepository, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return errCommentNotFound
	}

	called := false
	commentLikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error {
		called = true
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	_, err := u.LikeComment(ctxWithUser(), dto.LikeCommentRequest{ImageID: 100, CommentID: 11})

	require.Error(t, err)
	require.False(t, called)
}

func TestImageUsecaseImpl_LikeComment_CommentBelongsToAnotherImage(t *testing.T) {
	u, commentRepository, commentLikeRepository, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: id, ImageID: 999}
		return nil
	}

	called := false
	commentLikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error {
		called = true
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	_, err := u.LikeComment(ctxWithUser(), dto.LikeCommentRequest{ImageID: 100, CommentID: 11})

	require.Error(t, err)
	require.False(t, called)
}

func TestImageUsecaseImpl_UnlikeComment_Success_NoopWhenNotLiked(t *testing.T) {
	u, commentRepository, commentLikeRepository, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		*comment = entity.Comment{ID: id, ImageID: 100}
		return nil
	}

	deletedCalled := false
	commentLikeRepository.DeleteByUserIDAndCommentIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, commentID int64) (int64, error) {
		deletedCalled = true
		assert.Equal(t, int64(7), userID)
		assert.Equal(t, int64(11), commentID)
		return 0, nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	res, err := u.UnlikeComment(ctxWithUser(), dto.UnlikeCommentRequest{ImageID: 100, CommentID: 11})

	require.NoError(t, err)
	require.Equal(t, dto.CommentLikeResponse{LikeCount: 0, Liked: false}, res)
	require.True(t, deletedCalled)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestImageUsecaseImpl_UnlikeComment_CommentNotFound(t *testing.T) {
	u, commentRepository, _, mockDB := newCommentLikeUsecase(t)

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return errCommentNotFound
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	_, err := u.UnlikeComment(ctxWithUser(), dto.UnlikeCommentRequest{ImageID: 100, CommentID: 11})

	require.Error(t, err)
}

func TestImageUsecaseImpl_GetComment_LikeCountAndLiked(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	commentLikeRepository := &mock.CommentLikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                    gormDB,
		CommentRepository:     commentRepository,
		CommentLikeRepository: commentLikeRepository,
	}

	parentID := int64(30)
	commentRepository.FindTopLevelByImageIDFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*commentList = entity.CommentList{{ID: 30, ImageID: 100}}
		return nil
	}
	commentRepository.FindRepliesByParentIDsFunc = func(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error {
		*commentList = entity.CommentList{{ID: 41, ImageID: 100, ParentCommentID: &parentID}}
		return nil
	}

	commentLikeRepository.CountByCommentIDsFunc = func(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error) {
		assert.ElementsMatch(t, []int64{30, 41}, commentIDs)
		return map[int64]int64{30: 5, 41: 2}, nil
	}
	commentLikeRepository.FindLikedCommentIDsFunc = func(ctx context.Context, db *gorm.DB, userID int64, commentIDs []int64) (map[int64]struct{}, error) {
		assert.Equal(t, int64(7), userID)
		return map[int64]struct{}{41: {}}, nil
	}

	res, err := u.GetComment(ctxWithUser(), dto.GetCommentRequest{ImageID: 100})

	require.NoError(t, err)
	require.Len(t, res.Data, 1)
	require.Equal(t, 5, res.Data[0].LikeCount)
	require.False(t, res.Data[0].Liked)
	require.Len(t, res.Data[0].Replies, 1)
	require.Equal(t, 2, res.Data[0].Replies[0].LikeCount)
	require.True(t, res.Data[0].Replies[0].Liked)
}
