package notificationusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ NotificationUsecase = &NotificationUsecaseMwLogger{}

type NotificationUsecaseMwLogger struct {
	Next NotificationUsecase
}

func NewNotificationUsecaseMwLogger(next NotificationUsecase) *NotificationUsecaseMwLogger {
	return &NotificationUsecaseMwLogger{
		Next: next,
	}
}

func (u *NotificationUsecaseMwLogger) Record(ctx context.Context, req dto.OrderStatusEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.Record(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *NotificationUsecaseMwLogger) RecordReviewReceived(ctx context.Context, req dto.ReviewReceivedEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.RecordReviewReceived(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *NotificationUsecaseMwLogger) RecordReviewReply(ctx context.Context, req dto.ReviewRepliedEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.RecordReviewReply(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *NotificationUsecaseMwLogger) List(ctx context.Context, req dto.ListNotificationsRequest) (dto.ListNotificationsResponse, error) {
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

func (u *NotificationUsecaseMwLogger) UnreadCount(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.UnreadCount(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *NotificationUsecaseMwLogger) MarkRead(ctx context.Context, req dto.MarkNotificationReadRequest) (dto.NotificationResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.MarkRead(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (u *NotificationUsecaseMwLogger) MarkAllRead(ctx context.Context, req dto.MarkAllNotificationsReadRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.MarkAllRead(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (u *NotificationUsecaseMwLogger) RecordProductRemoved(ctx context.Context, req dto.ProductRemovedEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := u.Next.RecordProductRemoved(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}
