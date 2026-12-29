package chatusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ChatReportUsecase = &ChatReportUsecaseMwLogger{}

// ChatReportUsecaseMwLogger logs only ids and counts, because messages are private.
type ChatReportUsecaseMwLogger struct {
	Next ChatReportUsecase
}

func NewChatReportUsecaseMwLogger(next ChatReportUsecase) *ChatReportUsecaseMwLogger {
	return &ChatReportUsecaseMwLogger{
		Next: next,
	}
}

func (u *ChatReportUsecaseMwLogger) Create(ctx context.Context, req dto.CreateChatReportRequest) (dto.ChatReportResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id": res.ID,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatReportUsecaseMwLogger) List(ctx context.Context, req dto.ListChatReportsRequest) (dto.ListChatReportsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.List(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"count": len(res.Items),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatReportUsecaseMwLogger) Get(ctx context.Context, req dto.ChatReportRequest) (dto.ChatReportDetailResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Get(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      req.ID,
		"user_id": req.AdminID,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatReportUsecaseMwLogger) GetPhoto(ctx context.Context, req dto.GetChatReportPhotoRequest) (dto.ChatPhotoResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetPhoto(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      req.ID,
		"user_id": req.AdminID,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatReportUsecaseMwLogger) Resolve(ctx context.Context, req dto.ChatReportRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Resolve(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      req.ID,
		"user_id": req.AdminID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
