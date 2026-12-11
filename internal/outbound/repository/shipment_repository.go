package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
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

func (r *ShipmentRepositoryImpl) Create(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
	err := db.WithContext(ctx).Create(shipment).Error
	if err != nil {
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).Create")
	}
	return nil
}

func (r *ShipmentRepositoryImpl) FindByOrderID(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
	err := db.WithContext(ctx).
		Where(column.OrderID.Eq(orderID)).
		Take(shipment).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).FindByOrderID")
	}
	return nil
}

func (r *ShipmentRepositoryImpl) FindByOrderIDForUpdate(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).
		Where(column.OrderID.Eq(orderID)).
		Take(shipment).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).FindByOrderIDForUpdate")
	}
	return nil
}

// The reason MarkDelivered guards on the shipped status is because only a shipment already handed to the courier may be received, so a direct flip from preparing would skip the physical handover.
func (r *ShipmentRepositoryImpl) MarkDelivered(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
	updates := map[string]any{
		column.Status.Str():      entity.ShipmentStatusDelivered,
		column.DeliveredAt.Str(): gorm.Expr("now()"),
	}
	res := db.WithContext(ctx).Model(&entity.Shipment{}).
		Where(column.ID.Eq(shipment.ID)).
		Where(column.Status.Eq(entity.ShipmentStatusShipped)).
		Updates(updates)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*ShipmentRepositoryImpl).MarkDelivered")
	}
	if res.RowsAffected != 1 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("shipment changed"), http.StatusConflict), "shipment changed")
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).MarkDelivered")
	}
	shipment.Status = entity.ShipmentStatusDelivered
	deliveredAt := time.Now()
	shipment.DeliveredAt = &deliveredAt
	return nil
}
