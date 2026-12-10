package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ CommentLikeRepository = &CommentLikeRepositoryMwLogger{}

type CommentLikeRepositoryMwLogger struct {
	Next CommentLikeRepository
}

func NewCommentLikeRepositoryMwLogger(next CommentLikeRepository) *CommentLikeRepositoryMwLogger {
	return &CommentLikeRepositoryMwLogger{
		Next: next,
	}
}

func (r *CommentLikeRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, commentLike)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"commentLike": commentLike,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CommentLikeRepositoryMwLogger) DeleteByUserIDAndCommentID(ctx context.Context, db *gorm.DB, userID int64, commentID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	deleted, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.DeleteByUserIDAndCommentID(ctx, db, userID, commentID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"userID":    userID,
		"commentID": commentID,
		"deleted":   deleted,
	}
	logkit.LogMw(ctx, fields, err)

	return deleted, err
}

func (r *CommentLikeRepositoryMwLogger) CountByCommentIDs(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	counts, err := retrykit.DBRetryWithData(ctx, func() (map[int64]int64, error) {
		return r.Next.CountByCommentIDs(ctx, db, commentIDs)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"commentIDs": commentIDs,
		"counts":     counts,
	}
	logkit.LogMw(ctx, fields, err)

	return counts, err
}

func (r *CommentLikeRepositoryMwLogger) FindLikedCommentIDs(ctx context.Context, db *gorm.DB, userID int64, commentIDs []int64) (map[int64]struct{}, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	liked, err := retrykit.DBRetryWithData(ctx, func() (map[int64]struct{}, error) {
		return r.Next.FindLikedCommentIDs(ctx, db, userID, commentIDs)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"userID":     userID,
		"commentIDs": commentIDs,
		"liked":      liked,
	}
	logkit.LogMw(ctx, fields, err)

	return liked, err
}
