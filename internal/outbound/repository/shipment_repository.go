package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryShipment.go -pkg=mock . ShipmentRepository

type ShipmentRepository interface {
	Create(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error
	FindByOrderID(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error
	FindByOrderIDForUpdate(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error
	MarkDelivered(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error
	AddEvent(ctx context.Context, db *gorm.DB, event *entity.ShipmentEvent) error
	FindEvents(ctx context.Context, db *gorm.DB, eventList *entity.ShipmentEventList, shipmentID int64) error
	FindMovingIDs(ctx context.Context, db *gorm.DB, ids *[]int64, now time.Time, limit int, excludeIDs []int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, id int64) error
	SetNextStepAt(ctx context.Context, db *gorm.DB, shipmentID int64, at *time.Time) error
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
