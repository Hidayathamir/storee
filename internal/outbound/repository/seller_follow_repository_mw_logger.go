package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ SellerFollowRepository = &SellerFollowRepositoryMwLogger{}

type SellerFollowRepositoryMwLogger struct {
	Next SellerFollowRepository
}

func NewSellerFollowRepositoryMwLogger(next SellerFollowRepository) *SellerFollowRepositoryMwLogger {
	return &SellerFollowRepositoryMwLogger{
		Next: next,
	}
}

func (r *SellerFollowRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, follow)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"follow": follow,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *SellerFollowRepositoryMwLogger) DeleteByFollowerIDAndFollowingID(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	deleted, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.DeleteByFollowerIDAndFollowingID(ctx, db, followerID, followingID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"follower_id":  followerID,
		"following_id": followingID,
		"deleted":      deleted,
	}
	logkit.LogMw(ctx, fields, err)
	return deleted, err
}

func (r *SellerFollowRepositoryMwLogger) FindByFollowerIDAndFollowingID(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow, followerID int64, followingID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByFollowerIDAndFollowingID(ctx, db, follow, followerID, followingID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"follower_id":  followerID,
		"following_id": followingID,
		"follow":       follow,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *SellerFollowRepositoryMwLogger) FindPageFollowers(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followingID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPageFollowers(ctx, db, followList, followingID, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"following_id": followingID,
		"follows":      followList,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *SellerFollowRepositoryMwLogger) FindPageFollowing(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followerID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPageFollowing(ctx, db, followList, followerID, cursor, hasCursor, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"follower_id": followerID,
		"follows":     followList,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
