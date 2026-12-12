package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryShipment.go -pkg=mock . ShipmentRepository

// The reason there is no plain FindByID is because every shipment read either locks the row for a state flip or looks up the one shipment by order, so an unlocked read would only serve stale snapshots.
type ShipmentRepository interface {
	Create(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error
	FindByOrderID(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error
	FindByOrderIDForUpdate(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error
	MarkDelivered(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error
}

var _ ShipmentRepository = &ShipmentRepositoryImpl{}

type ShipmentRepositoryImpl struct {
	Cfg *config.Config
}

func NewShipmentRepository(cfg *config.Config) *ShipmentRepositoryImpl {
	return &ShipmentRepositoryImpl{
		Cfg: cfg,
	}
}
