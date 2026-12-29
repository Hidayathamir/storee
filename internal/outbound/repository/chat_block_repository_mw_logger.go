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

var _ ChatBlockRepository = &ChatBlockRepositoryMwLogger{}

type ChatBlockRepositoryMwLogger struct {
	Next ChatBlockRepository
}

func NewChatBlockRepositoryMwLogger(next ChatBlockRepository) *ChatBlockRepositoryMwLogger {
	return &ChatBlockRepositoryMwLogger{
		Next: next,
	}
}

func (r *ChatBlockRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, block *entity.ChatBlock) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, block)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": block.BlockerID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatBlockRepositoryMwLogger) Delete(ctx context.Context, db *gorm.DB, blockerID int64, blockedID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Delete(ctx, db, blockerID, blockedID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": blockerID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatBlockRepositoryMwLogger) FindBetween(ctx context.Context, db *gorm.DB, blockList *entity.ChatBlockList, userID int64, peerID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindBetween(ctx, db, blockList, userID, peerID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
