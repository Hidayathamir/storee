package shipmentusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

// The reason Create locks the order before inserting the shipment is because a paid order must gain exactly one shipment and flip to shipped, so lock, check, insert, and status flip commit or roll back together.
func (u *ShipmentUsecaseImpl) Create(ctx context.Context, req dto.CreateShipmentRequest) (dto.ShipmentResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
	}

	shipment := entity.Shipment{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		order := entity.Order{}
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, req.OrderID); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}

		existing := entity.Shipment{}
		if err := u.ShipmentRepository.FindByOrderID(ctx, tx, &existing, order.ID); err == nil {
			if order.Status == entity.OrderStatusCancelled {
				err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be shipped"), http.StatusConflict), "order cannot be shipped")
				return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
			}
			if existing.Status == entity.ShipmentStatusPreparing {
				shipment = existing
				return nil
			}
			err := errkit.SetMessage(errkit.SetCode(errors.New("order already shipped"), http.StatusConflict), "order already shipped")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}

		if order.Status != entity.OrderStatusPaid {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be shipped"), http.StatusConflict), "order cannot be shipped")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}

		now := time.Now()
		shipment = entity.Shipment{
			OrderID:        order.ID,
			Courier:        req.Courier,
			Service:        req.Service,
			TrackingNumber: req.TrackingNumber,
			Status:         entity.ShipmentStatusShipped,
			ShippedAt:      &now,
		}
		if err := u.ShipmentRepository.Create(ctx, tx, &shipment); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusShipped); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		// The reason the shipped event joins this transaction is because the buyer must learn the tracking number with the shipment itself, so the outbox row and the shipment row share one fate.
		event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusShipped, TrackingNumber: shipment.TrackingNumber}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
	}

	res := dto.ShipmentResponse{}
	converter.EntityShipmentToDtoShipmentResponse(shipment, &res)
	return res, nil
}

// The reason Complete locks the order and then the shipment is because the buyer receipt and the shipment delivery flip must move together, so a crash between them cannot leave one side advanced.
func (u *ShipmentUsecaseImpl) Complete(ctx context.Context, req dto.CompleteShipmentRequest) (dto.ShipmentResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
	}

	shipment := entity.Shipment{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		order := entity.Order{}
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, req.OrderID); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		if order.UserID != req.UserID {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}

		if err := u.ShipmentRepository.FindByOrderIDForUpdate(ctx, tx, &shipment, order.ID); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}

		if shipment.Status == entity.ShipmentStatusDelivered && order.Status == entity.OrderStatusCompleted {
			return nil
		}
		// The reason a delivered shipment on a still-shipped order only flips the order is because a lost race already delivered the shipment, so completing the order heals the divergence instead of stranding it.
		if shipment.Status == entity.ShipmentStatusDelivered && order.Status == entity.OrderStatusShipped {
			if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusCompleted); err != nil {
				return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
			}
			// The reason the heal path also emits the completed event is because the winning race may have rolled back before its event committed, so re-emitting here closes the gap and the consumer dedup makes a double emit harmless.
			event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusCompleted}
			if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
				return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
			}
			return nil
		}
		if order.Status != entity.OrderStatusShipped || shipment.Status != entity.ShipmentStatusShipped {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be completed"), http.StatusConflict), "order cannot be completed")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}

		if err := u.ShipmentRepository.MarkDelivered(ctx, tx, &shipment); err != nil {
			// The reason a lost delivery race returns the conflict instead of swallowing it is because the winner may have completed the order, so the caller must retry and read the healed state instead of trusting a false success.
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusCompleted); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		// The reason the completed event joins this transaction is because the delivery notice must not be lost when the order completes, so the outbox row and the completion share one fate.
		event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusCompleted}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		return nil
	})
	if err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
	}

	res := dto.ShipmentResponse{}
	converter.EntityShipmentToDtoShipmentResponse(shipment, &res)
	return res, nil
}

func (u *ShipmentUsecaseImpl) GetByOrderID(ctx context.Context, req dto.GetShipmentRequest) (dto.ShipmentResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}

	order := entity.Order{}
	if err := u.OrderRepository.FindByID(ctx, u.DB, &order, req.OrderID, req.UserID); err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}

	shipment := entity.Shipment{}
	if err := u.ShipmentRepository.FindByOrderID(ctx, u.DB, &shipment, order.ID); err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}

	res := dto.ShipmentResponse{}
	converter.EntityShipmentToDtoShipmentResponse(shipment, &res)
	return res, nil
}
