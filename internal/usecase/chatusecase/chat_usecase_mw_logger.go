package chatusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ ChatUsecase = &ChatUsecaseMwLogger{}

// ChatUsecaseMwLogger logs only ids and counts, because messages are private.
type ChatUsecaseMwLogger struct {
	Next ChatUsecase
}

func NewChatUsecaseMwLogger(next ChatUsecase) *ChatUsecaseMwLogger {
	return &ChatUsecaseMwLogger{
		Next: next,
	}
}

func (u *ChatUsecaseMwLogger) Send(ctx context.Context, req dto.SendChatRequest) (dto.ChatResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Send(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": req.UserID,
		"id":      res.ID,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatUsecaseMwLogger) SendPhoto(ctx context.Context, req dto.SendChatPhotoRequest) (dto.ChatResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.SendPhoto(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": req.UserID,
		"id":      res.ID,
		"count":   len(req.Data),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatUsecaseMwLogger) GetPhoto(ctx context.Context, req dto.GetChatPhotoRequest) (dto.ChatPhotoResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetPhoto(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": req.UserID,
		"id":      req.ID,
		"count":   len(res.Data),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatUsecaseMwLogger) ListConversations(ctx context.Context, req dto.ListConversationsRequest) (dto.ListConversationsResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListConversations(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": req.UserID,
		"count":   len(res.Items),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatUsecaseMwLogger) GetThread(ctx context.Context, req dto.GetThreadRequest) (dto.ThreadResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetThread(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": req.UserID,
		"count":   len(res.Items),
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatUsecaseMwLogger) MarkRead(ctx context.Context, req dto.MarkChatReadRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.MarkRead(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *ChatUsecaseMwLogger) UnreadCount(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.UnreadCount(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *ChatUsecaseMwLogger) Block(ctx context.Context, req dto.BlockChatRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Block(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": req.UserID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *ChatUsecaseMwLogger) Unblock(ctx context.Context, req dto.BlockChatRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Unblock(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": req.UserID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
