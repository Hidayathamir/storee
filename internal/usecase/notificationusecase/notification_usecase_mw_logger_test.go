package notificationusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/notificationusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewNotificationUsecaseMwLogger(t *testing.T) {
	u := notificationusecase.NewNotificationUsecaseMwLogger(&mock.NotificationUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestNotificationUsecaseMwLogger_AllMethods(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.NotificationUsecaseMock{}
	u := &notificationusecase.NotificationUsecaseMwLogger{Next: next}

	next.RecordFunc = func(ctx context.Context, req dto.OrderStatusEvent) error {
		return nil
	}
	next.ListFunc = func(ctx context.Context, req dto.ListNotificationsRequest) (dto.ListNotificationsResponse, error) {
		return dto.ListNotificationsResponse{Items: []dto.NotificationResponse{{ID: 1}}}, nil
	}
	next.UnreadCountFunc = func(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error) {
		return dto.UnreadCountResponse{UnreadCount: 1}, nil
	}
	next.MarkReadFunc = func(ctx context.Context, req dto.MarkNotificationReadRequest) (dto.NotificationResponse, error) {
		return dto.NotificationResponse{ID: 1}, nil
	}
	next.MarkAllReadFunc = func(ctx context.Context, req dto.MarkAllNotificationsReadRequest) error {
		return nil
	}

	require.Nil(t, u.Record(context.Background(), dto.OrderStatusEvent{}))

	list, err := u.List(context.Background(), dto.ListNotificationsRequest{})
	require.NotEmpty(t, list)
	require.Nil(t, err)

	count, err := u.UnreadCount(context.Background(), dto.GetUnreadCountRequest{})
	require.NotEmpty(t, count)
	require.Nil(t, err)

	res, err := u.MarkRead(context.Background(), dto.MarkNotificationReadRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)

	require.Nil(t, u.MarkAllRead(context.Background(), dto.MarkAllNotificationsReadRequest{}))
}
