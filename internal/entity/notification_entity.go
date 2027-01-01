package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// Notification is news about an order or about a product. The other ID is 0, and null in
// the database.
type Notification struct {
	ID        int64      `gorm:"column:id;primaryKey"`
	UserID    int64      `gorm:"column:user_id"`
	OrderID   int64      `gorm:"column:order_id;default:null"`
	ProductID int64      `gorm:"column:product_id;default:null"`
	Type      string     `gorm:"column:type"`
	Title     string     `gorm:"column:title"`
	Message   string     `gorm:"column:message"`
	ReadAt    *time.Time `gorm:"column:read_at"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time  `gorm:"column:updated_at;autoUpdateTime"`
}

func (n *Notification) TableName() string {
	return table.Notification
}

type NotificationList []Notification

const (
	NotificationTypeReviewReceived = "review_received"
	NotificationTypeReviewReplied  = "review_replied"
	NotificationTypeProductRemoved = "product_removed"

	NotificationTypeOrderPaid      = "order_paid"
	NotificationTypeOrderShipped   = "order_shipped"
	NotificationTypeOrderCompleted = "order_completed"
	NotificationTypeOrderDelivered = "order_delivered"
	NotificationTypeOrderCancelled = "order_cancelled"

	NotificationTypeOrderNotShipped     = "order_not_shipped"
	NotificationTypeOrderLatePayment    = "order_late_payment"
	NotificationTypeOrderReturnDisputed = "order_return_disputed"
	NotificationTypeOrderShopClosed     = "order_shop_closed"
	NotificationTypeOrderReturnRejected = "order_return_rejected"
	NotificationTypeOrderRefunded       = "order_refunded"

	NotificationTypeSellerToShip          = "seller_to_ship"
	NotificationTypeSellerNotShipped      = "seller_not_shipped"
	NotificationTypeSellerCancelled       = "seller_cancelled"
	NotificationTypeSellerReturnRequested = "seller_return_requested"
	NotificationTypeSellerRefunded        = "seller_refunded"
	NotificationTypeSellerPaidOut         = "seller_paid_out"
)
