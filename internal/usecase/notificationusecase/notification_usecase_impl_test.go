package notificationusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestNotificationUsecaseImpl_Record_Paid(t *testing.T) {
	f := newNotificationUsecase(t)
	f.Notification.CreateFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
		notification.ID = 11
		require.Equal(t, int64(7), notification.UserID)
		require.Equal(t, int64(99), notification.OrderID)
		require.Equal(t, entity.NotificationTypeOrderPaid, notification.Type)
		require.Equal(t, "Payment received", notification.Title)
		require.Contains(t, notification.Message, "order #99")
		return nil
	}

	err := f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusPaid})
	require.NoError(t, err)
}

func TestNotificationUsecaseImpl_Record_ShippedIncludesTracking(t *testing.T) {
	f := newNotificationUsecase(t)
	f.Notification.CreateFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
		require.Equal(t, entity.NotificationTypeOrderShipped, notification.Type)
		require.Contains(t, notification.Message, "TRK-1")
		return nil
	}

	err := f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusShipped, TrackingNumber: "TRK-1"})
	require.NoError(t, err)
}

func TestNotificationUsecaseImpl_Record_Completed(t *testing.T) {
	f := newNotificationUsecase(t)
	f.Notification.CreateFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
		require.Equal(t, entity.NotificationTypeOrderCompleted, notification.Type)
		return nil
	}

	err := f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusCompleted})
	require.NoError(t, err)
}

func TestNotificationUsecaseImpl_Record_InvalidStatus(t *testing.T) {
	f := newNotificationUsecase(t)

	err := f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: "nonsense_status"})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestNotificationUsecaseImpl_List_ReturnsItemsAndUnreadCount(t *testing.T) {
	f := newNotificationUsecase(t)

	res, err := f.Usecase.List(context.Background(), dto.ListNotificationsRequest{UserID: 7})
	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Equal(t, int64(21), res.Items[0].ID)
	require.Equal(t, int64(2), res.UnreadCount)
	require.False(t, res.HasMore)
}

func TestNotificationUsecaseImpl_UnreadCount(t *testing.T) {
	f := newNotificationUsecase(t)

	res, err := f.Usecase.UnreadCount(context.Background(), dto.GetUnreadCountRequest{UserID: 7})
	require.NoError(t, err)
	require.Equal(t, int64(2), res.UnreadCount)
}

func TestNotificationUsecaseImpl_MarkRead(t *testing.T) {
	f := newNotificationUsecase(t)
	f.Notification.MarkReadFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification, userID int64) error {
		require.Equal(t, int64(21), notification.ID)
		require.Equal(t, int64(7), userID)
		notification.UserID = userID
		notification.OrderID = 99
		notification.Type = entity.NotificationTypeOrderPaid
		return nil
	}

	res, err := f.Usecase.MarkRead(context.Background(), dto.MarkNotificationReadRequest{ID: 21, UserID: 7})
	require.NoError(t, err)
	require.Equal(t, int64(21), res.ID)
	require.Equal(t, int64(7), res.UserID)
}

func TestNotificationUsecaseImpl_MarkAllRead(t *testing.T) {
	f := newNotificationUsecase(t)

	err := f.Usecase.MarkAllRead(context.Background(), dto.MarkAllNotificationsReadRequest{UserID: 7})
	require.NoError(t, err)
}

func TestNotificationUsecaseImpl_Record_InvalidStatusIsNonRetryable(t *testing.T) {
	f := newNotificationUsecase(t)

	err := f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: "nonsense_status"})
	require.Error(t, err)
	assert.True(t, errkit.IsNonRetryable(err))
}

func TestNotificationUsecaseImpl_Record_RepositoryErrorStaysRetryable(t *testing.T) {
	f := newNotificationUsecase(t)
	f.Notification.CreateFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
		err := errkit.SetCode(errors.New("db down"), http.StatusInternalServerError)
		return errkit.AddFuncName(err, "notificationusecase_test.TestNotificationUsecaseImpl_Record_RepositoryErrorStaysRetryable")
	}

	err := f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusPaid})
	require.Error(t, err)
	assert.False(t, errkit.IsNonRetryable(err))
}

func TestNotificationUsecaseImpl_Record_Cancelled(t *testing.T) {
	f := newNotificationUsecase(t)
	var got entity.Notification
	f.Notification.CreateFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
		got = *notification
		return nil
	}
	err := f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: entity.OrderStatusCancelled})
	require.NoError(t, err)
	require.Equal(t, entity.NotificationTypeOrderCancelled, got.Type)
}

func TestNotificationUsecaseImpl_Record_KnowsEveryEvent(t *testing.T) {
	for status, want := range map[string]string{
		entity.OrderStatusPaid:              entity.NotificationTypeOrderPaid,
		entity.OrderStatusShipped:           entity.NotificationTypeOrderShipped,
		entity.OrderStatusCompleted:         entity.NotificationTypeOrderCompleted,
		entity.OrderStatusCancelled:         entity.NotificationTypeOrderCancelled,
		dto.OrderEventCancelledRefunded:     entity.NotificationTypeOrderCancelled,
		dto.OrderEventSellerCancelled:       entity.NotificationTypeSellerCancelled,
		dto.OrderEventNotShipped:            entity.NotificationTypeOrderNotShipped,
		dto.OrderEventLatePayment:           entity.NotificationTypeOrderLatePayment,
		dto.OrderEventReturnDisputed:        entity.NotificationTypeOrderReturnDisputed,
		dto.OrderEventReturnEscalated:       entity.NotificationTypeOrderReturnDisputed,
		dto.OrderEventShopClosed:            entity.NotificationTypeOrderShopClosed,
		dto.OrderEventReturnRejected:        entity.NotificationTypeOrderReturnRejected,
		dto.OrderEventDelivered:             entity.NotificationTypeOrderDelivered,
		dto.OrderEventRefunded:              entity.NotificationTypeOrderRefunded,
		dto.OrderEventSellerToShip:          entity.NotificationTypeSellerToShip,
		dto.OrderEventSellerNotShipped:      entity.NotificationTypeSellerNotShipped,
		dto.OrderEventSellerReturnRequested: entity.NotificationTypeSellerReturnRequested,
		dto.OrderEventSellerRefunded:        entity.NotificationTypeSellerRefunded,
		dto.OrderEventSellerPaidOut:         entity.NotificationTypeSellerPaidOut,
	} {
		t.Run(status, func(t *testing.T) {
			f := newNotificationUsecase(t)
			f.Notification.CreateFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
				require.Equal(t, want, notification.Type)
				return nil
			}
			require.NoError(t, f.Usecase.Record(context.Background(), dto.OrderStatusEvent{UserID: 7, OrderID: 99, Status: status}))
			require.Len(t, f.Notification.CreateCalls(), 1)
		})
	}
}

func TestNotificationUsecaseImpl_RecordReviewReceived(t *testing.T) {
	f := newNotificationUsecase(t)
	f.Notification.CreateFunc = func(context.Context, *gorm.DB, *entity.Notification) error { return nil }
	require.NoError(t, f.Usecase.RecordReviewReceived(context.Background(), dto.ReviewReceivedEvent{UserID: 7, ProductID: 5, ProductName: "Lamp", Rating: 2}))
	require.Equal(t, entity.Notification{
		UserID: 7, ProductID: 5, Type: entity.NotificationTypeReviewReceived,
		Title: "New review", Message: "A buyer gave Lamp 2 of 5 stars.",
	}, *f.Notification.CreateCalls()[0].Notification)

	err := f.Usecase.RecordReviewReceived(context.Background(), dto.ReviewReceivedEvent{UserID: 7})
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.Len(t, f.Notification.CreateCalls(), 1)
}

func TestNotificationUsecaseImpl_RecordReviewReply(t *testing.T) {
	f := newNotificationUsecase(t)
	f.Notification.CreateFunc = func(context.Context, *gorm.DB, *entity.Notification) error { return nil }
	require.NoError(t, f.Usecase.RecordReviewReply(context.Background(), dto.ReviewRepliedEvent{UserID: 7, ProductID: 5, ProductName: "Lamp"}))
	require.Equal(t, entity.Notification{
		UserID: 7, ProductID: 5, Type: entity.NotificationTypeReviewReplied,
		Title: "Reply to your review", Message: "The seller of Lamp answered your review.",
	}, *f.Notification.CreateCalls()[0].Notification)

	err := f.Usecase.RecordReviewReply(context.Background(), dto.ReviewRepliedEvent{UserID: 7})
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.Len(t, f.Notification.CreateCalls(), 1)
}
