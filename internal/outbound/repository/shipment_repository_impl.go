package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).FindByOrderID")
	}
	return nil
}

func (r *ShipmentRepositoryImpl) FindByOrderIDForUpdate(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).
		Where(column.OrderID.Eq(orderID)).
		Take(shipment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).FindByOrderIDForUpdate")
	}
	return nil
}

func (r *ShipmentRepositoryImpl) MarkDelivered(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
	updates := map[string]any{
		column.Status.Str():      entity.ShipmentStatusDelivered,
		column.DeliveredAt.Str(): gorm.Expr("now()"),
		column.NextStepAt.Str():  nil,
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

// AddEvent stores a step of the parcel. A step that exists already stays as it is.
func (r *ShipmentRepositoryImpl) AddEvent(ctx context.Context, db *gorm.DB, event *entity.ShipmentEvent) error {
	if err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(event).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).AddEvent")
	}
	return nil
}

// FindEvents returns the steps of a parcel, oldest first.
func (r *ShipmentRepositoryImpl) FindEvents(ctx context.Context, db *gorm.DB, eventList *entity.ShipmentEventList, shipmentID int64) error {
	q, arg := column.ShipmentID.Eq(shipmentID)
	if err := db.WithContext(ctx).Where(q, arg).Order(column.ID.Str()).Find(eventList).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).FindEvents")
	}
	return nil
}

// FindMovingIDs returns the parcels that the courier must move now.
func (r *ShipmentRepositoryImpl) FindMovingIDs(ctx context.Context, db *gorm.DB, ids *[]int64, now time.Time, limit int, excludeIDs []int64) error {
	query := db.WithContext(ctx).Model(&entity.Shipment{}).Where(column.NextStepAt.Str()+" <= ?", now)
	if len(excludeIDs) > 0 {
		query = query.Where(column.ID.Str()+" not in ?", excludeIDs)
	}
	if err := query.Order(column.NextStepAt.Str()).Limit(limit).Pluck(column.ID.Str(), ids).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).FindMovingIDs")
	}
	return nil
}

func (r *ShipmentRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, id int64) error {
	q, arg := column.ID.Eq(id)
	err := db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where(q, arg).Take(shipment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

// SetNextStepAt plans the next step of a parcel. Nil stops the courier.
func (r *ShipmentRepositoryImpl) SetNextStepAt(ctx context.Context, db *gorm.DB, shipmentID int64, at *time.Time) error {
	q, arg := column.ID.Eq(shipmentID)
	err := db.WithContext(ctx).Model(&entity.Shipment{}).Where(q, arg).Update(column.NextStepAt.Str(), at).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ShipmentRepositoryImpl).SetNextStepAt")
	}
	return nil
}
