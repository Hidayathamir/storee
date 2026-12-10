package savedusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ SavedUsecase = &SavedUsecaseMwLogger{}

type SavedUsecaseMwLogger struct {
	Next SavedUsecase
}

func NewSavedUsecaseMwLogger(next SavedUsecase) *SavedUsecaseMwLogger {
	return &SavedUsecaseMwLogger{
		Next: next,
	}
}

func (u *SavedUsecaseMwLogger) Save(ctx context.Context, req dto.SaveImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Save(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *SavedUsecaseMwLogger) Unsave(ctx context.Context, req dto.UnsaveImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Unsave(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *SavedUsecaseMwLogger) List(ctx context.Context, req dto.SavedPostsRequest) (dto.SavedPostsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.List(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
