package payoutusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ PayoutUsecase = &PayoutUsecaseMwLogger{}

// PayoutUsecaseMwLogger logs no bank account.
type PayoutUsecaseMwLogger struct {
	Next PayoutUsecase
}

func NewPayoutUsecaseMwLogger(next PayoutUsecase) *PayoutUsecaseMwLogger {
	return &PayoutUsecaseMwLogger{Next: next}
}

func (u *PayoutUsecaseMwLogger) Balance(ctx context.Context, sellerID int64) (dto.SellerBalanceResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Balance(ctx, sellerID)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": sellerID,
		"res":       res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *PayoutUsecaseMwLogger) Create(ctx context.Context, req dto.CreatePayoutRequest) (dto.PayoutResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id":  req.SellerID,
		"request_id": req.RequestID,
		"amount":     req.Amount,
		"id":         res.ID,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *PayoutUsecaseMwLogger) List(ctx context.Context, req dto.ListPayoutsRequest) (dto.ListPayoutsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.List(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"seller_id": req.SellerID,
		"found":     len(res.Items),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
