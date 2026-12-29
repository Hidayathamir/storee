package dto

import "time"

type ShipmentResponse struct {
	ID             int64      `json:"id"`
	OrderID        int64      `json:"order_id"`
	Courier        string     `json:"courier"`
	Service        string     `json:"service"`
	TrackingNumber string     `json:"tracking_number"`
	Status         string     `json:"status"`
	ShippedAt      *time.Time `json:"shipped_at"`
	DeliveredAt    *time.Time `json:"delivered_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateShipmentRequest struct {
	Actor          Actor  `json:"-"`
	OrderID        int64  `json:"-"               validate:"required"`
	Courier        string `json:"courier"         validate:"required,max=100"`
	Service        string `json:"service"         validate:"omitempty,max=100"`
	TrackingNumber string `json:"tracking_number" validate:"required,max=255"`
}

type CompleteShipmentRequest struct {
	OrderID int64 `json:"-" validate:"required"`
	UserID  int64 `json:"-" validate:"required"`
}

type GetShipmentRequest struct {
	Actor   Actor `json:"-"`
	OrderID int64 `json:"-" validate:"required"`
	UserID  int64 `json:"-" validate:"required"`
}
