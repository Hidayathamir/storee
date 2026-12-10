package hashtagusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ HashtagUsecase = &HashtagUsecaseMwLogger{}

type HashtagUsecaseMwLogger struct {
	Next HashtagUsecase
}

func NewHashtagUsecaseMwLogger(next HashtagUsecase) *HashtagUsecaseMwLogger {
	return &HashtagUsecaseMwLogger{
		Next: next,
	}
}

func (u *HashtagUsecaseMwLogger) SyncImageHashtags(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.SyncImageHashtags(ctx, db, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *HashtagUsecaseMwLogger) RemoveImageHashtags(ctx context.Context, db *gorm.DB, req dto.RemoveImageHashtagsRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.RemoveImageHashtags(ctx, db, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *HashtagUsecaseMwLogger) GetImagesByTag(ctx context.Context, req dto.HashtagImagesRequest) (dto.HashtagImagesResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetImagesByTag(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
