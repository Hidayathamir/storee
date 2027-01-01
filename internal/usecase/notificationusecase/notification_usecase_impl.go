package notificationusecase

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxtx"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func (u *NotificationUsecaseImpl) Record(ctx context.Context, req dto.OrderStatusEvent) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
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
	if err := u.create(ctx, &item); err != nil {
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).Record")
	}
	return nil
}

// RecordReviewReceived stores the news in the transaction of ctx, so it exists only
// together with the review.
func (u *NotificationUsecaseImpl) RecordReviewReceived(ctx context.Context, req dto.ReviewReceivedEvent) error {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).RecordReviewReceived")
	}
	item := entity.Notification{
		UserID:    req.UserID,
		ProductID: req.ProductID,
		Type:      entity.NotificationTypeReviewReceived,
		Title:     "New review",
		Message:   fmt.Sprintf("A buyer gave %s %d of 5 stars.", req.ProductName, req.Rating),
	}
	if err := u.create(ctx, &item); err != nil {
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).RecordReviewReceived")
	}
	return nil
}

// RecordReviewReply stores the news in the transaction of ctx, so it exists only
// together with the reply.
func (u *NotificationUsecaseImpl) RecordReviewReply(ctx context.Context, req dto.ReviewRepliedEvent) error {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).RecordReviewReply")
	}
	item := entity.Notification{
		UserID:    req.UserID,
		ProductID: req.ProductID,
		Type:      entity.NotificationTypeReviewReplied,
		Title:     "Reply to your review",
		Message:   fmt.Sprintf("The seller of %s answered your review.", req.ProductName),
	}
	if err := u.create(ctx, &item); err != nil {
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).RecordReviewReply")
	}
	return nil
}

// RecordProductRemoved also stores the news in the transaction of ctx.
func (u *NotificationUsecaseImpl) RecordProductRemoved(ctx context.Context, req dto.ProductRemovedEvent) error {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).RecordProductRemoved")
	}
	item := entity.Notification{
		UserID:    req.UserID,
		ProductID: req.ProductID,
		Type:      entity.NotificationTypeProductRemoved,
		Title:     "Product removed",
		Message:   fmt.Sprintf("An admin removed %s. Reason: %s", req.ProductName, req.Reason),
	}
	if err := u.create(ctx, &item); err != nil {
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).RecordProductRemoved")
	}
	return nil
}

// create stores the notification and then tells the open pages of the user to load it.
func (u *NotificationUsecaseImpl) create(ctx context.Context, item *entity.Notification) error {
	if err := u.NotificationRepository.Create(ctx, ctxtx.DB(ctx, u.DB), item); err != nil {
		return errkit.AddFuncName(err, "notificationusecase.(*NotificationUsecaseImpl).create")
	}
	// The reason the signal waits for the commit is because a page that loads earlier does not see the notification.
	ctxtx.AfterCommit(ctx, func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		// The reason the error is only logged is because the notification is stored already, and the pages also ask for it by themselves.
		if err := u.NotificationPublisher.PublishCreated(ctx, item.UserID); err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).Warn("could not publish a notification")
		}
	})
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
	case entity.OrderStatusCancelled:
		return entity.NotificationTypeOrderCancelled, "Order cancelled", fmt.Sprintf("Your order #%d was cancelled and any reserved stock has been released.", req.OrderID)
	case entity.OrderStatusCompleted:
		return entity.NotificationTypeOrderCompleted, "Order completed", fmt.Sprintf("Your order #%d has been delivered. Thank you for shopping with us.", req.OrderID)
	case dto.OrderEventNotShipped:
		return entity.NotificationTypeOrderNotShipped, "Order cancelled and refunded", fmt.Sprintf("The seller did not ship order #%d in time. We cancelled it and refunded your money.", req.OrderID)
	case dto.OrderEventCancelledRefunded:
		return entity.NotificationTypeOrderCancelled, "Order cancelled and refunded", fmt.Sprintf("You cancelled order #%d. We refunded your money.", req.OrderID)
	case dto.OrderEventLatePayment:
		return entity.NotificationTypeOrderLatePayment, "Late payment refunded", fmt.Sprintf("Your payment for order #%d came after the deadline. We refunded your money.", req.OrderID)
	case dto.OrderEventReturnDisputed:
		return entity.NotificationTypeOrderReturnDisputed, "Seller disputes your return", fmt.Sprintf("The seller does not agree with the return of order #%d. We review it and decide.", req.OrderID)
	case dto.OrderEventReturnEscalated:
		return entity.NotificationTypeOrderReturnDisputed, "We review your return", fmt.Sprintf("The shop of order #%d is closed. We review your return and decide.", req.OrderID)
	case dto.OrderEventShopClosed:
		return entity.NotificationTypeOrderShopClosed, "Order cancelled and refunded", fmt.Sprintf("The shop of order #%d is closed. We cancelled the order and refunded your money.", req.OrderID)
	case dto.OrderEventDelivered:
		return entity.NotificationTypeOrderDelivered, "Parcel delivered", fmt.Sprintf("The parcel of order #%d is delivered. Check it, then confirm the receipt.", req.OrderID)
	case dto.OrderEventReturnRejected:
		return entity.NotificationTypeOrderReturnRejected, "Return rejected", fmt.Sprintf("We reviewed the return of order #%d and rejected it. Open the order to read why.", req.OrderID)
	case dto.OrderEventRefunded:
		return entity.NotificationTypeOrderRefunded, "Return approved", fmt.Sprintf("The return of order #%d is approved. We refunded your money.", req.OrderID)
	case dto.OrderEventSellerToShip:
		return entity.NotificationTypeSellerToShip, "New order to ship", fmt.Sprintf("Order #%d is paid. Ship it before the deadline, or it is cancelled and refunded.", req.OrderID)
	case dto.OrderEventSellerNotShipped:
		return entity.NotificationTypeSellerNotShipped, "Order cancelled", fmt.Sprintf("You did not ship order #%d in time. It is cancelled and the buyer got a refund.", req.OrderID)
	case dto.OrderEventSellerCancelled:
		return entity.NotificationTypeSellerCancelled, "Order cancelled", fmt.Sprintf("The buyer cancelled order #%d before you shipped it. Do not send it.", req.OrderID)
	case dto.OrderEventSellerReturnRequested:
		return entity.NotificationTypeSellerReturnRequested, "Return requested", fmt.Sprintf("The buyer wants to return order #%d. Answer before the deadline, or the buyer gets a refund.", req.OrderID)
	case dto.OrderEventSellerRefunded:
		return entity.NotificationTypeSellerRefunded, "Order refunded", fmt.Sprintf("The return of order #%d is approved. The buyer got a refund.", req.OrderID)
	case dto.OrderEventSellerPaidOut:
		return entity.NotificationTypeSellerPaidOut, "Money released", fmt.Sprintf("Order #%d is completed. Its money is now in your balance.", req.OrderID)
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
