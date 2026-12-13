package dto

import "time"

type NotificationResponse struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	OrderID   int64      `json:"order_id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type OrderStatusEvent struct {
	UserID         int64  `json:"user_id"                   validate:"required"`
	OrderID        int64  `json:"order_id"                  validate:"required"`
	Status         string `json:"status"                    validate:"required,oneof=paid shipped completed cancelled"`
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
