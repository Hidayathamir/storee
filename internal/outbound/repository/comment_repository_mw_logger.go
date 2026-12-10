package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ CommentRepository = &CommentRepositoryMwLogger{}

type CommentRepositoryMwLogger struct {
	Next CommentRepository
}

func NewCommentRepositoryMwLogger(next CommentRepository) *CommentRepositoryMwLogger {
	return &CommentRepositoryMwLogger{
		Next: next,
	}
}

func (r *CommentRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, comment *entity.Comment) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, comment)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"comment": comment,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CommentRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, comment, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"comment": comment,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CommentRepositoryMwLogger) DeleteByID(ctx context.Context, db *gorm.DB, comment *entity.Comment) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteByID(ctx, db, comment)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"comment": comment,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CommentRepositoryMwLogger) FindTopLevelByImageID(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindTopLevelByImageID(ctx, db, commentList, imageID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"commentList": commentList,
		"imageID":     imageID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CommentRepositoryMwLogger) FindRepliesByParentIDs(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindRepliesByParentIDs(ctx, db, commentList, parentIDs)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"commentList": commentList,
		"parentIDs":   parentIDs,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CommentRepositoryMwLogger) DeleteRepliesByParentID(ctx context.Context, db *gorm.DB, parentCommentID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	affected, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.DeleteRepliesByParentID(ctx, db, parentCommentID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"parentCommentID": parentCommentID,
		"affected":        affected,
	}
	logkit.LogMw(ctx, fields, err)

	return affected, err
}

func (r *CommentRepositoryMwLogger) UpdateCommentByID(ctx context.Context, db *gorm.DB, id int64, text string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.UpdateCommentByID(ctx, db, id, text)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":   id,
		"text": text,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
