package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type Shipment struct {
	ID             int64      `gorm:"column:id;primaryKey"`
	OrderID        int64      `gorm:"column:order_id"`
	Courier        string     `gorm:"column:courier"`
	Service        string     `gorm:"column:service"`
	TrackingNumber string     `gorm:"column:tracking_number"`
	Status         string     `gorm:"column:status"`
	ShippedAt      *time.Time `gorm:"column:shipped_at"`
	DeliveredAt    *time.Time `gorm:"column:delivered_at"`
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
