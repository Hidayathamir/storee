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

var _ CategoryRepository = &CategoryRepositoryMwLogger{}

type CategoryRepositoryMwLogger struct {
	Next CategoryRepository
}

func NewCategoryRepositoryMwLogger(next CategoryRepository) *CategoryRepositoryMwLogger {
	return &CategoryRepositoryMwLogger{
		Next: next,
	}
}

func (r *CategoryRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, category *entity.Category) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, category)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"category": category,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CategoryRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, category *entity.Category) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, category)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"category": category,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CategoryRepositoryMwLogger) Delete(ctx context.Context, db *gorm.DB, category *entity.Category) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Delete(ctx, db, category)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"category": category,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CategoryRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, category, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":       id,
		"category": category,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CategoryRepositoryMwLogger) FindAll(ctx context.Context, db *gorm.DB, categoryList *entity.CategoryList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindAll(ctx, db, categoryList)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"categoryList": categoryList,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *CategoryRepositoryMwLogger) CountProducts(ctx context.Context, db *gorm.DB, categoryID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	total, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.CountProducts(ctx, db, categoryID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"category_id": categoryID,
		"total":       total,
	}
	logkit.LogMw(ctx, fields, err)

	return total, err
}

func (r *CategoryRepositoryMwLogger) CountChildren(ctx context.Context, db *gorm.DB, parentID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	total, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.CountChildren(ctx, db, parentID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"parent_id": parentID,
		"total":     total,
	}
	logkit.LogMw(ctx, fields, err)

	return total, err
}
