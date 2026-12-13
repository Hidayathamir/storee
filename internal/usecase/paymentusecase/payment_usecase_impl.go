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
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, req.OrderID); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}
		if order.UserID != req.UserID {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}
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
		if err := u.PaymentRepository.FindPendingByOrderID(ctx, tx, &existing, order.ID); err == nil {
			payment = existing
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Pay")
		}

		method := req.Method
		if method == "" {
			method = defaultPaymentMethod
		}
		payment = entity.Payment{
			OrderID: order.ID,
			UserID:  req.UserID,
			Method:  method,
			Status:  entity.PaymentStatusPending,
			Amount:  order.Total,
			Token:   uuid.NewString(),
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

		order := entity.Order{}
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, payment.OrderID); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}

		if order.Status == entity.OrderStatusCancelled {
			if err := u.PaymentRepository.MarkFailed(ctx, tx, &payment); err != nil {
				if isPaymentConflict(err) {
					return nil
				}
				return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
			}
			return nil
		}
		if order.Status == entity.OrderStatusPendingPayment && !order.ExpiresAt.IsZero() && !time.Now().Before(order.ExpiresAt) {
			// The reason the payment is failed here is because the deadline
			// passed before confirm and a payment must never be marked paid;
			// this mirrors the cancelled branch, and stock returns when the
			// expiry sweep cancels the order (at most one poll interval).
			if err := u.PaymentRepository.MarkFailed(ctx, tx, &payment); err != nil {
				if isPaymentConflict(err) {
					return nil
				}
				return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
			}
			return nil
		}
		if order.Status != entity.OrderStatusPendingPayment {
			if order.Status == entity.OrderStatusPaid {
				if err := u.PaymentRepository.MarkPaid(ctx, tx, &payment); err != nil {
					if isPaymentConflict(err) {
						return nil
					}
					return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
				}
				event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusPaid}
				if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
					return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
				}
				return nil
			}
			err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be paid"), http.StatusConflict), "order cannot be paid")
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}

		if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusPaid); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}
		if err := u.PaymentRepository.MarkPaid(ctx, tx, &payment); err != nil {
			if isPaymentConflict(err) {
				return nil
			}
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}
		event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusPaid}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}
		return nil
	})
	if err != nil {
		return dto.PaymentResponse{}, errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
	}

	payment.Token = ""
	res := dto.PaymentResponse{}
	converter.EntityPaymentToDtoPaymentResponse(payment, &res)
	return res, nil
}

func isPaymentConflict(err error) bool {
	return errkit.GetHTTPError(err).HTTPCode == http.StatusConflict
}
