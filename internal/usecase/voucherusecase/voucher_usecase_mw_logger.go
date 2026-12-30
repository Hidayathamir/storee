package voucherusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ VoucherUsecase = &VoucherUsecaseMwLogger{}

type VoucherUsecaseMwLogger struct {
	Next VoucherUsecase
}

func NewVoucherUsecaseMwLogger(next VoucherUsecase) *VoucherUsecaseMwLogger {
	return &VoucherUsecaseMwLogger{
		Next: next,
	}
}

func (u *VoucherUsecaseMwLogger) Create(ctx context.Context, req dto.CreateVoucherRequest) (dto.VoucherResponse, error) {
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

func (u *VoucherUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateVoucherRequest) (dto.VoucherResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Update(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *VoucherUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteVoucherRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Delete(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *VoucherUsecaseMwLogger) GetByID(ctx context.Context, req dto.GetVoucherRequest) (dto.VoucherResponse, error) {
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

func (u *VoucherUsecaseMwLogger) List(ctx context.Context, req dto.ListVouchersRequest) (dto.ListVouchersResponse, error) {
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

func (u *VoucherUsecaseMwLogger) ListOfShop(ctx context.Context, req dto.ListShopVouchersRequest) (dto.ListVouchersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListOfShop(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
