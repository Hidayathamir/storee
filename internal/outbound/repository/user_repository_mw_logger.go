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

var _ UserRepository = &UserRepositoryMwLogger{}

type UserRepositoryMwLogger struct {
	Next UserRepository
}

func NewUserRepositoryMwLogger(next UserRepository) *UserRepositoryMwLogger {
	return &UserRepositoryMwLogger{
		Next: next,
	}
}

func (r *UserRepositoryMwLogger) CountByUsername(ctx context.Context, db *gorm.DB, username string) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	total, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.CountByUsername(ctx, db, username)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"username": username,
		"total":    total,
	}
	logkit.LogMw(ctx, fields, err)

	return total, err
}

func (r *UserRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, user *entity.User) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, user)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user": userForLog(user),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *UserRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, user, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":   id,
		"user": userForLog(user),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *UserRepositoryMwLogger) FindByUsername(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByUsername(ctx, db, user, username)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"username": username,
		"user":     userForLog(user),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *UserRepositoryMwLogger) FindByEmailForUpdate(ctx context.Context, db *gorm.DB, user *entity.User, email string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByEmailForUpdate(ctx, db, user, email)
	})
	telemetry.RecordError(span, err)
	logkit.LogMw(ctx, logrus.Fields{}, err)
	return err
}

func (r *UserRepositoryMwLogger) FindByVerificationToken(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByVerificationToken(ctx, db, user, token)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user": userForLog(user),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *UserRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, user *entity.User) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, user)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user": userForLog(user),
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *UserRepositoryMwLogger) FindByIDs(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDs(ctx, db, userList, ids)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"ids":      ids,
		"userList": userList,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *UserRepositoryMwLogger) FindByUsernames(ctx context.Context, db *gorm.DB, userList *entity.UserList, usernames []string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByUsernames(ctx, db, userList, usernames)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"usernames": usernames,
		"userList":  userList,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func userForLog(user *entity.User) *entity.User {
	if user == nil {
		return nil
	}
	safe := *user
	safe.Password = ""
	safe.VerificationToken = ""
	return &safe
}

func (r *UserRepositoryMwLogger) FindByIDForUpdate(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDForUpdate(ctx, db, user, id)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id": id,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *UserRepositoryMwLogger) FindBanned(ctx context.Context, db *gorm.DB, userList *entity.UserList, beforeID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindBanned(ctx, db, userList, beforeID, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"count": len(*userList),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *UserRepositoryMwLogger) FindShopStats(ctx context.Context, db *gorm.DB, stats *entity.ShopStats, sellerID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindShopStats(ctx, db, stats, sellerID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"stats":    stats,
		"sellerID": sellerID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
