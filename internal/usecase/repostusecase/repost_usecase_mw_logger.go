package repostusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ RepostUsecase = &RepostUsecaseMwLogger{}

type RepostUsecaseMwLogger struct {
	Next RepostUsecase
}

func NewRepostUsecaseMwLogger(next RepostUsecase) *RepostUsecaseMwLogger {
	return &RepostUsecaseMwLogger{
		Next: next,
	}
}

func (u *RepostUsecaseMwLogger) Repost(ctx context.Context, req dto.RepostImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Repost(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *RepostUsecaseMwLogger) Unrepost(ctx context.Context, req dto.UnrepostImageRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Unrepost(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (u *RepostUsecaseMwLogger) List(ctx context.Context, req dto.RepostsRequest) (dto.RepostsResponse, error) {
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
