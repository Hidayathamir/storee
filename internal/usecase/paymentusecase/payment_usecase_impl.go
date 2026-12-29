package paymentusecase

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
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	defaultPaymentMethod = "mock_card"
	confirmTopic         = "payment.confirm"
)

func (u *PaymentUsecaseImpl) Pay(ctx context.Context, req dto.CreatePaymentRequest) (dto.PaymentResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PaymentResponse{}, errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
	}

	payment := entity.Payment{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		order := entity.Order{}
		if err := u.OrderRepository.FindByID(ctx, tx, &order, req.OrderID); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}
		if order.UserID != req.UserID {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}
		orders := entity.OrderList{}
		if err := u.OrderRepository.FindByCheckoutIDForUpdate(ctx, tx, &orders, order.CheckoutID); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}
		// The reason the order is read again from the locked rows is because a cancel can change it before the lock.
		order = orders[0]
		if order.Status != entity.OrderStatusPendingPayment {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be paid"), http.StatusConflict), "order cannot be paid")
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}
		if !order.ExpiresAt.IsZero() && !time.Now().Before(order.ExpiresAt) {
			// The reason the expiry guard runs here is because the sweep may
			// lag, but an expired order must never take a new payment; stock
			// returns at sweep time.
			err := errkit.SetMessage(errkit.SetCode(errors.New("order expired"), http.StatusConflict), "order expired")
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}

		existing := entity.Payment{}
		if err := u.PaymentRepository.FindPendingByCheckoutID(ctx, tx, &existing, order.CheckoutID); err == nil {
			payment = existing
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}

		method := req.Method
		if method == "" {
			method = defaultPaymentMethod
		}
		var amount int64
		for _, o := range orders {
			amount += o.Total
		}
		payment = entity.Payment{
			CheckoutID: order.CheckoutID,
			UserID:     req.UserID,
			Method:     method,
			Status:     entity.PaymentStatusPending,
			Amount:     amount,
			Token:      uuid.NewString(),
		}
		if err := u.PaymentRepository.Create(ctx, tx, &payment); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}
		return nil
	})
	if err != nil {
		return dto.PaymentResponse{}, errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
	}

	res := dto.PaymentResponse{}
	converter.EntityPaymentToDtoPaymentResponse(payment, &res)
	return res, nil
}

func (u *PaymentUsecaseImpl) Confirm(ctx context.Context, req dto.ConfirmPaymentRequest) (dto.PaymentResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PaymentResponse{}, errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
	}

	offset := req.ID
	payment := entity.Payment{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.PaymentRepository.FindByIDForUpdate(ctx, tx, &payment, req.ID); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}
		if payment.Status == entity.PaymentStatusPending {
			if req.Token == "" || req.Token != payment.Token {
				err := errkit.SetMessage(errkit.SetCode(errors.New("invalid payment token"), http.StatusUnauthorized), "invalid payment token")
				return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
			}
		}

		isNew, err := u.IdempotencyRepository.InsertIfNotExists(ctx, tx, payment.Token, confirmTopic, confirmTopic, 1, offset)
		if err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}
		if !isNew {
			return nil
		}

		if payment.Status == entity.PaymentStatusPaid {
			return nil
		}
		if payment.Status != entity.PaymentStatusPending {
			return nil
		}

		orders := entity.OrderList{}
		if err := u.OrderRepository.FindByCheckoutIDForUpdate(ctx, tx, &orders, payment.CheckoutID); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}
		// The reason the first order decides is because all orders of a checkout stay pending_payment until one step pays or cancels all of them.
		order := orders[0]

		expired := order.Status == entity.OrderStatusPendingPayment && !order.ExpiresAt.IsZero() && !time.Now().Before(order.ExpiresAt)
		if order.Status == entity.OrderStatusCancelled || expired {
			return u.refundLate(ctx, tx, &payment, orders)
		}
		if order.Status != entity.OrderStatusPendingPayment {
			if order.Status == entity.OrderStatusPaid {
				if err := u.PaymentRepository.MarkPaid(ctx, tx, &payment); err != nil {
					if isPaymentConflict(err) {
						return nil
					}
					return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
				}
				return u.sendPaid(ctx, tx, orders)
			}
			err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be paid"), http.StatusConflict), "order cannot be paid")
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}

		shipBy := time.Now().Add(u.Config.GetOrderShipTTL())
		for i := range orders {
			orders[i].ExpiresAt = shipBy
			if err := u.OrderRepository.UpdateStatus(ctx, tx, &orders[i], entity.OrderStatusPaid); err != nil {
				return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
			}
		}
		if err := u.PaymentRepository.MarkPaid(ctx, tx, &payment); err != nil {
			if isPaymentConflict(err) {
				return nil
			}
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}
		return u.sendPaid(ctx, tx, orders)
	})
	if err != nil {
		return dto.PaymentResponse{}, errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
	}

	payment.Token = ""
	res := dto.PaymentResponse{}
	converter.EntityPaymentToDtoPaymentResponse(payment, &res)
	return res, nil
}

// refundLate gives the money of a payment back when it comes after the deadline.
// The expiry sweep returns the stock of orders that are still pending.
func (u *PaymentUsecaseImpl) refundLate(ctx context.Context, tx *gorm.DB, payment *entity.Payment, orders entity.OrderList) error {
	caller := "paymentusecase.(*PaymentUsecaseImpl).refundLate"
	if err := u.PaymentRepository.MarkRefunded(ctx, tx, payment); err != nil {
		if isPaymentConflict(err) {
			return nil
		}
		return errkit.AddFuncName(err, caller)
	}
	for _, order := range orders {
		refund := entity.Refund{OrderID: order.ID, UserID: order.UserID, Amount: order.Total, Reason: entity.RefundReasonLatePayment}
		if err := u.OrderRepository.CreateRefund(ctx, tx, &refund); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: dto.OrderEventLatePayment}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, caller)
		}
	}
	return nil
}

// sendPaid tells the buyer that each order of the checkout is paid, and each
// seller to ship.
func (u *PaymentUsecaseImpl) sendPaid(ctx context.Context, tx *gorm.DB, orders entity.OrderList) error {
	for _, order := range orders {
		event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusPaid}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).sendPaid")
		}
		if order.SellerID == nil {
			continue
		}
		event = dto.OrderStatusEvent{UserID: *order.SellerID, OrderID: order.ID, Status: dto.OrderEventSellerToShip}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).sendPaid")
		}
	}
	return nil
}

func isPaymentConflict(err error) bool {
	return errkit.GetHTTPError(err).HTTPCode == http.StatusConflict
}
