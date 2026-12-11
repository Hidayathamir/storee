package paymentusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ PaymentUsecase = &PaymentUsecaseMwLogger{}

type PaymentUsecaseMwLogger struct {
	Next PaymentUsecase
}

func NewPaymentUsecaseMwLogger(next PaymentUsecase) *PaymentUsecaseMwLogger {
	return &PaymentUsecaseMwLogger{
		Next: next,
	}
}

func (u *PaymentUsecaseMwLogger) Pay(ctx context.Context, req dto.CreatePaymentRequest) (dto.PaymentResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Pay(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *PaymentUsecaseMwLogger) Confirm(ctx context.Context, req dto.ConfirmPaymentRequest) (dto.PaymentResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Confirm(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
