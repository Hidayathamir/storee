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

var _ ProductReportRepository = &ProductReportRepositoryMwLogger{}

type ProductReportRepositoryMwLogger struct {
	Next ProductReportRepository
}

func NewProductReportRepositoryMwLogger(next ProductReportRepository) *ProductReportRepositoryMwLogger {
	return &ProductReportRepositoryMwLogger{
		Next: next,
	}
}

func (r *ProductReportRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, report *entity.ProductReport) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, report)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"report": report}, err)
	return err
}

func (r *ProductReportRepositoryMwLogger) FindPage(ctx context.Context, db *gorm.DB, reportList *entity.ProductReportList, resolved bool, beforeID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindPage(ctx, db, reportList, resolved, beforeID, limit)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"resolved": resolved, "before_id": beforeID, "count": len(*reportList)}, err)
	return err
}

func (r *ProductReportRepositoryMwLogger) Resolve(ctx context.Context, db *gorm.DB, id int64, adminID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Resolve(ctx, db, id, adminID)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"id": id, "admin_id": adminID}, err)
	return err
}

func (r *ProductReportRepositoryMwLogger) ResolveOfProduct(ctx context.Context, db *gorm.DB, productID int64, adminID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ResolveOfProduct(ctx, db, productID, adminID)
	})
	telemetry.RecordError(span, err)

	logkit.LogMw(ctx, logrus.Fields{"product_id": productID, "admin_id": adminID}, err)
	return err
}
