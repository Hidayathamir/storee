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

var _ ChatReportRepository = &ChatReportRepositoryMwLogger{}

type ChatReportRepositoryMwLogger struct {
	Next ChatReportRepository
}

func NewChatReportRepositoryMwLogger(next ChatReportRepository) *ChatReportRepositoryMwLogger {
	return &ChatReportRepositoryMwLogger{
		Next: next,
	}
}

func (r *ChatReportRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, report *entity.ChatReport) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, report)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id": report.ID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatReportRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, report *entity.ChatReport, id int64, adminID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, report, id, adminID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id": id,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatReportRepositoryMwLogger) FindPage(ctx context.Context, db *gorm.DB, reportList *entity.ChatReportList, adminID int64, resolved bool, beforeID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPage(ctx, db, reportList, adminID, resolved, beforeID, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"count": len(*reportList),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatReportRepositoryMwLogger) Resolve(ctx context.Context, db *gorm.DB, id int64, adminID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Resolve(ctx, db, id, adminID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id": id,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
