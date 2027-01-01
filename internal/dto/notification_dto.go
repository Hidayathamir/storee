package dto

import "time"

// NotificationResponse is news about an order or about a product. The other ID is 0.
type NotificationResponse struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	OrderID   int64      `json:"order_id"`
	ProductID int64      `json:"product_id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// The reason events have their own names is because one status can mean different news, for example cancelled by the buyer or by a missed deadline. Events with seller go to the seller.
const (
	OrderEventDelivered             = "delivered"
	OrderEventNotShipped            = "not_shipped"
	OrderEventLatePayment           = "late_payment"
	OrderEventReturnDisputed        = "return_disputed"
	OrderEventReturnEscalated       = "return_escalated"
	OrderEventShopClosed            = "shop_closed"
	OrderEventReturnRejected        = "return_rejected"
	OrderEventRefunded              = "refunded"
	OrderEventCancelledRefunded     = "cancelled_refunded"
	OrderEventSellerToShip          = "seller_to_ship"
	OrderEventSellerCancelled       = "seller_cancelled"
	OrderEventSellerNotShipped      = "seller_not_shipped"
	OrderEventSellerReturnRequested = "seller_return_requested"
	OrderEventSellerRefunded        = "seller_refunded"
	OrderEventSellerPaidOut         = "seller_paid_out"
)

type OrderStatusEvent struct {
	UserID         int64  `json:"user_id"                   validate:"required"`
	OrderID        int64  `json:"order_id"                  validate:"required"`
	Status         string `json:"status"                    validate:"required,oneof=delivered paid shipped completed cancelled not_shipped late_payment return_disputed return_escalated shop_closed return_rejected refunded seller_to_ship seller_not_shipped seller_return_requested seller_refunded seller_paid_out cancelled_refunded seller_cancelled"`
	TrackingNumber string `json:"tracking_number,omitempty"`
}

type ListNotificationsRequest struct {
	UserID int64  `json:"-"      validate:"required"`
	Cursor string `json:"cursor"`
	Limit  int    `json:"limit"  validate:"min=0"`
}

type ListNotificationsResponse struct {
	Items       []NotificationResponse `json:"items"`
	NextCursor  string                 `json:"next_cursor"`
	HasMore     bool                   `json:"has_more"`
	UnreadCount int64                  `json:"unread_count"`
}

type GetUnreadCountRequest struct {
	UserID int64 `json:"-" validate:"required"`
}

type UnreadCountResponse struct {
	UnreadCount int64 `json:"unread_count"`
}

type MarkNotificationReadRequest struct {
	ID     int64 `json:"-" validate:"required"`
	UserID int64 `json:"-" validate:"required"`
}

type MarkAllNotificationsReadRequest struct {
	UserID int64 `json:"-" validate:"required"`
}

// ReviewRepliedEvent tells the author of a review that the seller answered it.
type ReviewRepliedEvent struct {
	UserID      int64  `json:"user_id"      validate:"required"`
	ProductID   int64  `json:"product_id"   validate:"required"`
	ProductName string `json:"product_name" validate:"required"`
}

// ReviewReceivedEvent tells a seller that a buyer wrote a review.
type ReviewReceivedEvent struct {
	UserID      int64  `json:"user_id"      validate:"required"`
	ProductID   int64  `json:"product_id"   validate:"required"`
	ProductName string `json:"product_name" validate:"required"`
	Rating      int    `json:"rating"       validate:"required"`
}

// ProductRemovedEvent tells a seller that an admin took a product down.
type ProductRemovedEvent struct {
	UserID      int64  `json:"user_id"      validate:"required"`
	ProductID   int64  `json:"product_id"   validate:"required"`
	ProductName string `json:"product_name" validate:"required"`
	Reason      string `json:"reason"       validate:"required"`
}
