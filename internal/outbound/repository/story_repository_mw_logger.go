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

var _ StoryRepository = &StoryRepositoryMwLogger{}

type StoryRepositoryMwLogger struct {
	Next StoryRepository
}

func NewStoryRepositoryMwLogger(next StoryRepository) *StoryRepositoryMwLogger {
	return &StoryRepositoryMwLogger{
		Next: next,
	}
}

func (r *StoryRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, story *entity.Story) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, story)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"story": story,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *StoryRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, story, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"story": story,
		"id":    id,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *StoryRepositoryMwLogger) FindActiveByUserID(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, now time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindActiveByUserID(ctx, db, storyList, userID, now)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"story_list": storyList,
		"user":       userID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *StoryRepositoryMwLogger) FindActiveFeedByFollowerID(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, now time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindActiveFeedByFollowerID(ctx, db, storyList, followerID, now)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"story_list": storyList,
		"follower":   followerID,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *StoryRepositoryMwLogger) DeleteByID(ctx context.Context, db *gorm.DB, story *entity.Story) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.DeleteByID(ctx, db, story)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"story": story,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
