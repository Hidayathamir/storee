package orderusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ OrderUsecase = &OrderUsecaseMwLogger{}

type OrderUsecaseMwLogger struct {
	Next OrderUsecase
}

func NewOrderUsecaseMwLogger(next OrderUsecase) *OrderUsecaseMwLogger {
	return &OrderUsecaseMwLogger{
		Next: next,
	}
}

func (u *OrderUsecaseMwLogger) Create(ctx context.Context, req dto.CreateOrderRequest) (dto.CheckoutResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *OrderUsecaseMwLogger) GetByID(ctx context.Context, req dto.GetOrderRequest) (dto.OrderResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetByID(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *OrderUsecaseMwLogger) List(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.List(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *OrderUsecaseMwLogger) Cancel(ctx context.Context, req dto.CancelOrderRequest) (dto.OrderResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	res, err := u.Next.Cancel(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *OrderUsecaseMwLogger) ExpirePending(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()
	scanned, res, failedIDs, err := u.Next.ExpirePending(ctx, now, limit, excludeIDs)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"now":        now,
		"limit":      limit,
		"excludeIDs": excludeIDs,
		"scanned":    scanned,
		"res":        res,
		"failedIDs":  failedIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return scanned, res, failedIDs, err
}

func (u *OrderUsecaseMwLogger) CancelUnshipped(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	scanned, done, failedIDs, err := u.Next.CancelUnshipped(ctx, now, limit, excludeIDs)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"now":        now,
		"limit":      limit,
		"excludeIDs": excludeIDs,
		"scanned":    scanned,
		"done":       done,
		"failedIDs":  failedIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return scanned, done, failedIDs, err
}

func (u *OrderUsecaseMwLogger) SellerBalance(ctx context.Context, sellerID int64) (dto.SellerBalanceResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.SellerBalance(ctx, sellerID)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"res":       res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *OrderUsecaseMwLogger) CancelOfBannedSellers(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	scanned, done, failedIDs, err := u.Next.CancelOfBannedSellers(ctx, now, limit, excludeIDs)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"now":        now,
		"limit":      limit,
		"excludeIDs": excludeIDs,
		"scanned":    scanned,
		"done":       done,
		"failedIDs":  failedIDs,
	}
	logkit.LogMw(ctx, fields, err)
	return scanned, done, failedIDs, err
}

func (u *OrderUsecaseMwLogger) SellerDashboard(ctx context.Context, req dto.GetSellerDashboardRequest) (dto.SellerDashboardResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.SellerDashboard(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
