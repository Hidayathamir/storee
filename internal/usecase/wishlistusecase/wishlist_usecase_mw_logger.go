package wishlistusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ WishlistUsecase = &WishlistUsecaseMwLogger{}

type WishlistUsecaseMwLogger struct {
	Next WishlistUsecase
}

func NewWishlistUsecaseMwLogger(next WishlistUsecase) *WishlistUsecaseMwLogger {
	return &WishlistUsecaseMwLogger{
		Next: next,
	}
}

func (u *WishlistUsecaseMwLogger) Add(ctx context.Context, req dto.AddWishlistItemRequest) (dto.WishlistItemResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Add(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *WishlistUsecaseMwLogger) Remove(ctx context.Context, req dto.RemoveWishlistItemRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Remove(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *WishlistUsecaseMwLogger) List(ctx context.Context, req dto.ListWishlistRequest) (dto.ListWishlistResponse, error) {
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

func (u *WishlistUsecaseMwLogger) GetStatus(ctx context.Context, req dto.GetWishlistStatusRequest) (dto.WishlistStatusResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetStatus(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
