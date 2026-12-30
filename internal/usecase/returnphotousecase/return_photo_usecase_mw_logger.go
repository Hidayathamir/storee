package returnphotousecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ReturnPhotoUsecase = &ReturnPhotoUsecaseMwLogger{}

// ReturnPhotoUsecaseMwLogger logs only the size of a photo, because photos are private.
type ReturnPhotoUsecaseMwLogger struct {
	Next ReturnPhotoUsecase
}

func NewReturnPhotoUsecaseMwLogger(next ReturnPhotoUsecase) *ReturnPhotoUsecaseMwLogger {
	return &ReturnPhotoUsecaseMwLogger{Next: next}
}

func (u *ReturnPhotoUsecaseMwLogger) Add(ctx context.Context, req dto.AddReturnPhotoRequest) (dto.AddReturnPhotoResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Add(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"order_id": req.OrderID,
		"user_id":  req.UserID,
		"count":    len(req.Data),
		"res":      res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ReturnPhotoUsecaseMwLogger) Get(ctx context.Context, req dto.GetReturnPhotoRequest) (dto.PhotoResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Get(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req":   req,
		"count": len(res.Data),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
