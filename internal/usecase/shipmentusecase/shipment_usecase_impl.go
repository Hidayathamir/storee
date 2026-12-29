package shipmentusecase

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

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
		if err := u.authorizeShipment(ctx, tx, req.Actor, order.ID); err != nil {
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

		courier, service, err := courierOf(order, req)
		if err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		now := time.Now()
		shipment = entity.Shipment{
			OrderID:        order.ID,
			Courier:        courier,
			Service:        service,
			TrackingNumber: req.TrackingNumber,
			Status:         entity.ShipmentStatusShipped,
			ShippedAt:      &now,
			NextStepAt:     new(now.Add(u.Config.GetOrderCourierStep())),
		}
		if err := u.ShipmentRepository.Create(ctx, tx, &shipment); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		if err := u.ShipmentRepository.AddEvent(ctx, tx, &entity.ShipmentEvent{ShipmentID: shipment.ID, Status: entity.ShipmentEventPickedUp}); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		order.ExpiresAt = now.Add(u.Config.GetOrderAutoComplete())
		if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusShipped); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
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

// courierOf returns the courier that the buyer paid for. An order from before shipping
// costs has none, so the seller names it.
func courierOf(order entity.Order, req dto.CreateShipmentRequest) (courier string, service string, err error) {
	if order.ShippingCourier == "" {
		if req.Courier == "" {
			err := errkit.SetMessage(errkit.SetCode(errors.New("courier is required"), http.StatusBadRequest), "courier is required")
			return "", "", errkit.AddFuncName(err, "shipmentusecase.courierOf")
		}
		return req.Courier, req.Service, nil
	}
	if (req.Courier != "" && !strings.EqualFold(req.Courier, order.ShippingCourier)) || (req.Service != "" && !strings.EqualFold(req.Service, order.ShippingService)) {
		msg := "the buyer chose " + order.ShippingCourier + " " + order.ShippingService
		err := errkit.SetMessage(errkit.SetCode(errors.New("another courier"), http.StatusBadRequest), msg)
		return "", "", errkit.AddFuncName(err, "shipmentusecase.courierOf")
	}
	return order.ShippingCourier, order.ShippingService, nil
}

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
		// The reason an open return request does not block the receipt is because the buyer ends the request with it.
		if shipment.Status == entity.ShipmentStatusPreparing || (order.Status != entity.OrderStatusShipped && !isReturnOpen(order)) {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be completed"), http.StatusConflict), "order cannot be completed")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		if err := u.completeTx(ctx, tx, &order, &shipment, entity.OrderStatusCompleted); err != nil {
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
	if err := u.OrderRepository.FindByID(ctx, u.DB, &order, req.OrderID); err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}
	if order.UserID != req.UserID && !req.Actor.ManagesAny(order.SellerIDs()) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}

	shipment := entity.Shipment{}
	if err := u.ShipmentRepository.FindByOrderID(ctx, u.DB, &shipment, order.ID); err != nil {
		// The reason a missing shipment returns an empty response is because a paid order legitimately has no shipment yet and the order-detail page polls this lookup.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.ShipmentResponse{OrderID: order.ID}, nil
		}
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}

	res := dto.ShipmentResponse{}
	converter.EntityShipmentToDtoShipmentResponse(shipment, &res)
	events := entity.ShipmentEventList{}
	if err := u.ShipmentRepository.FindEvents(ctx, u.DB, &events, shipment.ID); err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}
	res.Events = converter.EntityShipmentEventsToDtoShipmentEvents(events)
	return res, nil
}

// authorizeShipment lets an admin or a seller of at least one item ship the order.
func (u *ShipmentUsecaseImpl) authorizeShipment(ctx context.Context, tx *gorm.DB, actor dto.Actor, orderID int64) error {
	itemList := entity.OrderItemList{}
	if err := u.OrderRepository.FindItemsByOrderID(ctx, tx, &itemList, orderID); err != nil {
		return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).authorizeShipment")
	}
	for _, item := range itemList {
		if actor.Manages(item.SellerID) {
			return nil
		}
	}
	if err := actor.Authorize(nil); err != nil {
		return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).authorizeShipment")
	}
	return nil
}

// completeTx ends a locked order for good and releases the money to the seller.
// Event is what the buyer hears.
func (u *ShipmentUsecaseImpl) completeTx(ctx context.Context, tx *gorm.DB, order *entity.Order, shipment *entity.Shipment, event string) error {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).completeTx"
	if shipment.Status != entity.ShipmentStatusDelivered {
		if err := u.ShipmentRepository.MarkDelivered(ctx, tx, shipment); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		if err := u.ShipmentRepository.AddEvent(ctx, tx, &entity.ShipmentEvent{ShipmentID: shipment.ID, Status: entity.ShipmentEventDelivered}); err != nil {
			return errkit.AddFuncName(err, caller)
		}
	}
	if isReturnOpen(*order) {
		decision := entity.ReturnDecisionWithdrawn
		if event == dto.OrderEventReturnRejected {
			decision = entity.ReturnDecisionRejected
		}
		if _, err := u.saveReturn(ctx, tx, order.ID, func(ret *entity.OrderReturn) { ret.Decision = decision }); err != nil {
			return errkit.AddFuncName(err, caller)
		}
	}
	if err := u.OrderRepository.UpdateStatus(ctx, tx, order, entity.OrderStatusCompleted); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	if err := u.countSold(ctx, tx, order.ID); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	if err := u.send(ctx, tx, *order, event, dto.OrderEventSellerPaidOut); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	return nil
}

// countSold adds the units of a completed order to its products and tells search.
func (u *ShipmentUsecaseImpl) countSold(ctx context.Context, tx *gorm.DB, orderID int64) error {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).countSold"
	itemList := entity.OrderItemList{}
	if err := u.OrderRepository.FindItemsByOrderID(ctx, tx, &itemList, orderID); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	sold := map[int64]int64{}
	for _, item := range itemList {
		sold[item.ProductID] += int64(item.Quantity)
	}
	// The reason the products are sorted is because two orders that lock them in a different order would wait for each other.
	for _, productID := range slices.Sorted(maps.Keys(sold)) {
		if err := u.ProductRepository.AddSold(ctx, tx, productID, sold[productID]); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: productID}); err != nil {
			return errkit.AddFuncName(err, caller)
		}
	}
	return nil
}

// send tells the buyer and the seller of an order what happened. An empty event
// is not sent.
func (u *ShipmentUsecaseImpl) send(ctx context.Context, tx *gorm.DB, order entity.Order, buyer string, seller string) error {
	events := []dto.OrderStatusEvent{}
	if buyer != "" {
		events = append(events, dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: buyer})
	}
	if seller != "" && order.SellerID != nil {
		events = append(events, dto.OrderStatusEvent{UserID: *order.SellerID, OrderID: order.ID, Status: seller})
	}
	for _, event := range events {
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).send")
		}
	}
	return nil
}
