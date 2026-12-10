package addressusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ AddressUsecase = &AddressUsecaseMwLogger{}

type AddressUsecaseMwLogger struct {
	Next AddressUsecase
}

func NewAddressUsecaseMwLogger(next AddressUsecase) *AddressUsecaseMwLogger {
	return &AddressUsecaseMwLogger{
		Next: next,
	}
}

func (u *AddressUsecaseMwLogger) Create(ctx context.Context, req dto.CreateAddressRequest) (dto.AddressResponse, error) {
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

func (u *AddressUsecaseMwLogger) Update(ctx context.Context, req dto.UpdateAddressRequest) (dto.AddressResponse, error) {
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

func (u *AddressUsecaseMwLogger) Delete(ctx context.Context, req dto.DeleteAddressRequest) error {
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

func (u *AddressUsecaseMwLogger) GetByID(ctx context.Context, req dto.GetAddressRequest) (dto.AddressResponse, error) {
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

func (u *AddressUsecaseMwLogger) List(ctx context.Context, req dto.ListAddressesRequest) ([]dto.AddressResponse, error) {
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

func (u *AddressUsecaseMwLogger) SetDefault(ctx context.Context, req dto.SetDefaultAddressRequest) (dto.AddressResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.SetDefault(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
