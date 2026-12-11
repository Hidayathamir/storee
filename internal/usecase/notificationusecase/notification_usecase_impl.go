package notificationusecase

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

// The reason Record builds the text from the status instead of trusting the event payload is because the event carries only ids, so the wording must stay defined next to the status it describes.
func (u *NotificationUsecaseImpl) Record(ctx context.Context, req dto.OrderStatusEvent) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		// The reason a validation failure is non-retryable is because the event payload will never become valid on redelivery, so it must go straight to the DLQ instead of looping through retries.
		err = errkit.SetCode(errkit.WrapNonRetryable(err), http.StatusBadRequest)
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).Record")
	}

	notificationType, title, message := notificationText(req)
	item := entity.Notification{
		UserID:  req.UserID,
		OrderID: req.OrderID,
		Type:    notificationType,
		Title:   title,
		Message: message,
	}
	if err := u.NotificationRepository.Create(ctx, u.DB, &item); err != nil {
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).Record")
	}
	return nil
}

func notificationText(req dto.OrderStatusEvent) (string, string, string) {
	switch req.Status {
	case entity.OrderStatusShipped:
		message := fmt.Sprintf("Your order #%d has shipped.", req.OrderID)
		if req.TrackingNumber != "" {
			message = fmt.Sprintf("Your order #%d has shipped. Tracking number: %s.", req.OrderID, req.TrackingNumber)
		}
		return entity.NotificationTypeOrderShipped, "Order shipped", message
	case entity.OrderStatusCompleted:
		return entity.NotificationTypeOrderCompleted, "Order completed", fmt.Sprintf("Your order #%d has been delivered. Thank you for shopping with us.", req.OrderID)
	default:
		return entity.NotificationTypeOrderPaid, "Payment received", fmt.Sprintf("Your payment for order #%d was received. We are preparing your order.", req.OrderID)
	}
}

func (u *NotificationUsecaseImpl) List(ctx context.Context, req dto.ListNotificationsRequest) (dto.ListNotificationsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListNotificationsResponse{}, errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).List")
	}

	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return dto.ListNotificationsResponse{}, errkit.AddFuncName(derr, "notificationusecase.(*NotificationUsecaseImpl).List")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	notificationList := entity.NotificationList{}
	if err := u.NotificationRepository.FindPageByUserID(ctx, u.DB, &notificationList, req.UserID, cursor, hasCursor, limit+1); err != nil {
		return dto.ListNotificationsResponse{}, errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).List")
	}

	hasMore := len(notificationList) > limit
	if hasMore {
		notificationList = notificationList[:limit]
	}

	unreadCount, err := u.NotificationRepository.CountUnreadByUserID(ctx, u.DB, req.UserID)
	if err != nil {
		return dto.ListNotificationsResponse{}, errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).List")
	}

	items := make([]dto.NotificationResponse, 0, len(notificationList))
	for _, item := range notificationList {
		res := dto.NotificationResponse{}
		converter.EntityNotificationToDtoNotificationResponse(item, &res)
		items = append(items, res)
	}

	nextCursor := ""
	if hasMore && len(notificationList) > 0 {
		last := notificationList[len(notificationList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return dto.ListNotificationsResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore, UnreadCount: unreadCount}, nil
}

func (u *NotificationUsecaseImpl) UnreadCount(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UnreadCountResponse{}, errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).UnreadCount")
	}

	count, err := u.NotificationRepository.CountUnreadByUserID(ctx, u.DB, req.UserID)
	if err != nil {
		return dto.UnreadCountResponse{}, errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).UnreadCount")
	}
	return dto.UnreadCountResponse{UnreadCount: count}, nil
}

func (u *NotificationUsecaseImpl) MarkRead(ctx context.Context, req dto.MarkNotificationReadRequest) (dto.NotificationResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.NotificationResponse{}, errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).MarkRead")
	}

	notification := entity.Notification{ID: req.ID}
	if err := u.NotificationRepository.MarkRead(ctx, u.DB, &notification, req.UserID); err != nil {
		return dto.NotificationResponse{}, errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).MarkRead")
	}

	res := dto.NotificationResponse{}
	converter.EntityNotificationToDtoNotificationResponse(notification, &res)
	return res, nil
}

func (u *NotificationUsecaseImpl) MarkAllRead(ctx context.Context, req dto.MarkAllNotificationsReadRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).MarkAllRead")
	}

	if _, err := u.NotificationRepository.MarkAllRead(ctx, u.DB, req.UserID); err != nil {
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).MarkAllRead")
	}
	return nil
}
