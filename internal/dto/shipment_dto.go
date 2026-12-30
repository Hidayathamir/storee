package dto

import "time"

type ShipmentResponse struct {
	ID             int64                   `json:"id"`
	OrderID        int64                   `json:"order_id"`
	Courier        string                  `json:"courier"`
	Service        string                  `json:"service"`
	TrackingNumber string                  `json:"tracking_number"`
	Status         string                  `json:"status"`
	ShippedAt      *time.Time              `json:"shipped_at"`
	DeliveredAt    *time.Time              `json:"delivered_at"`
	Events         []ShipmentEventResponse `json:"events"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
}

// CreateShipmentRequest ships an order. The buyer chose the courier at checkout, so
// Courier is necessary only for an order from before shipping costs.
type CreateShipmentRequest struct {
	Actor          Actor  `json:"-"`
	OrderID        int64  `json:"-"               validate:"required"`
	Courier        string `json:"courier"         validate:"omitempty,max=100"`
	Service        string `json:"service"         validate:"omitempty,max=100"`
	TrackingNumber string `json:"tracking_number" validate:"required,max=255"`
}

type CompleteShipmentRequest struct {
	OrderID int64 `json:"-" validate:"required"`
	UserID  int64 `json:"-" validate:"required"`
}

type RequestReturnRequest struct {
	OrderID int64  `json:"-"      validate:"required"`
	UserID  int64  `json:"-"      validate:"required"`
	Reason  string `json:"reason" validate:"required,oneof=not_received damaged wrong_item not_as_described other"`
	Detail  string `json:"detail" validate:"omitempty,max=1000"`
}

type DisputeReturnRequest struct {
	Actor   Actor  `json:"-"`
	OrderID int64  `json:"-"    validate:"required"`
	Note    string `json:"note" validate:"required,max=1000"`
}

// DecideReturnRequest approves or rejects a return. An admin must give a note, and
// the buyer and the seller see it.
type DecideReturnRequest struct {
	Actor   Actor  `json:"-"`
	OrderID int64  `json:"-"    validate:"required"`
	Note    string `json:"note" validate:"omitempty,max=1000"`
}

type GetShipmentRequest struct {
	Actor   Actor `json:"-"`
	OrderID int64 `json:"-" validate:"required"`
	UserID  int64 `json:"-" validate:"required"`
}

// ShipmentEventResponse is one step of the parcel: picked_up, in_transit,
// out_for_delivery or delivered.
type ShipmentEventResponse struct {
	Status    string    `json:"status"`
	Place     string    `json:"place"`
	CreatedAt time.Time `json:"created_at"`
}
