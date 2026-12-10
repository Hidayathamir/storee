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

var _ StoryViewRepository = &StoryViewRepositoryMwLogger{}

type StoryViewRepositoryMwLogger struct {
	Next StoryViewRepository
}

func NewStoryViewRepositoryMwLogger(next StoryViewRepository) *StoryViewRepositoryMwLogger {
	return &StoryViewRepositoryMwLogger{
		Next: next,
	}
}

func (r *StoryViewRepositoryMwLogger) CreateIfAbsent(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	created, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		return r.Next.CreateIfAbsent(ctx, db, storyView)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"storyView": storyView,
		"created":   created,
	}
	logkit.LogMw(ctx, fields, err)
	return created, err
}

func (r *StoryViewRepositoryMwLogger) FindSeenStoryIDsByViewerID(ctx context.Context, db *gorm.DB, storyIDs []int64, viewerID int64) ([]int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	seenStoryIDs, err := retrykit.DBRetryWithData(ctx, func() ([]int64, error) {
		return r.Next.FindSeenStoryIDsByViewerID(ctx, db, storyIDs, viewerID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"storyIDs": storyIDs,
		"viewerID": viewerID,
	}
	logkit.LogMw(ctx, fields, err)
	return seenStoryIDs, err
}

func (r *StoryViewRepositoryMwLogger) FindViewersByStoryID(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindViewersByStoryID(ctx, db, storyViewerList, storyID, cursorCreatedAt, cursorID, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"storyID": storyID,
		"limit":   limit,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
