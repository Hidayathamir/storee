package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// Shipment is the parcel of an order. NextStepAt is when the simulated courier moves it
// again.
type Shipment struct {
	ID             int64      `gorm:"column:id;primaryKey"`
	OrderID        int64      `gorm:"column:order_id"`
	Courier        string     `gorm:"column:courier"`
	Service        string     `gorm:"column:service"`
	TrackingNumber string     `gorm:"column:tracking_number"`
	Status         string     `gorm:"column:status"`
	ShippedAt      *time.Time `gorm:"column:shipped_at"`
	DeliveredAt    *time.Time `gorm:"column:delivered_at"`
	NextStepAt     *time.Time `gorm:"column:next_step_at"`
	CreatedAt      time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;autoUpdateTime"`
}

func (s *Shipment) TableName() string {
	return table.Shipment
}

type ShipmentList []Shipment

const (
	ShipmentStatusPreparing = "preparing"
	ShipmentStatusShipped   = "shipped"
	ShipmentStatusDelivered = "delivered"
)

// ShipmentEvent is one step of the parcel. Place is a city or a district.
type ShipmentEvent struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	ShipmentID int64     `gorm:"column:shipment_id"`
	Status     string    `gorm:"column:status"`
	Place      string    `gorm:"column:place"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (e *ShipmentEvent) TableName() string {
	return table.ShipmentEvent
}

type ShipmentEventList []ShipmentEvent

const (
	ShipmentEventPickedUp       = "picked_up"
	ShipmentEventInTransit      = "in_transit"
	ShipmentEventOutForDelivery = "out_for_delivery"
	ShipmentEventDelivered      = "delivered"
)

// NextEvent returns the step after the last one, or false when the parcel is delivered.
func (l ShipmentEventList) NextEvent(address *DeliveryAddress) (ShipmentEvent, bool) {
	city, district := "", ""
	if address != nil {
		city, district = address.City, address.District
	}
	last := ""
	if len(l) > 0 {
		last = l[len(l)-1].Status
	}
	switch last {
	case "":
		return ShipmentEvent{Status: ShipmentEventPickedUp}, true
	case ShipmentEventPickedUp:
		return ShipmentEvent{Status: ShipmentEventInTransit, Place: city}, true
	case ShipmentEventInTransit:
		return ShipmentEvent{Status: ShipmentEventOutForDelivery, Place: district}, true
	case ShipmentEventOutForDelivery:
		return ShipmentEvent{Status: ShipmentEventDelivered}, true
	}
	return ShipmentEvent{}, false
}
