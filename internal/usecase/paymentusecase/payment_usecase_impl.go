package paymentusecase

import (
	"context"
	"errors"
	"net/http"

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

// The reason Pay returns the existing pending payment instead of erroring is because a buyer who lost the checkout page must be able to retry without a second payment row, so the create is idempotent per order.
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

// The reason Confirm checks the idempotency table inside the same transaction as the status flips is because a replayed gateway callback must be a no-op that still returns the paid payment, so the key insert and the flips commit or roll back together.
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
		// The reason only the first confirm validates the token is because a replay after success must stay a harmless no-op instead of failing on a token the gateway no longer sends.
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
			// The reason a failed payment stays failed on replay is because the mock gateway never retries a failed charge, so confirming again must not resurrect it.
			return nil
		}

		order := entity.Order{}
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, payment.OrderID); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}

		// The reason a cancelled order fails the payment instead of erroring is because the gateway already took the money decision, so the payment must record the rejection and no error may retry the callback forever.
		if order.Status == entity.OrderStatusCancelled {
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
				// The reason the reconcile path also emits the paid event is because the first confirm may never have landed its event, so re-emitting here closes the gap and the consumer dedup makes a double emit harmless.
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
		// The reason the paid event joins this transaction is because the buyer must never miss the notification for a payment that committed, so the outbox row and the status flips share one fate.
		event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusPaid}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
		}
		return nil
	})
	if err != nil {
		return dto.PaymentResponse{}, errkit.AddFuncName(err, "paymentusecase.(*PaymentUsecaseImpl).Confirm")
	}

	// The reason Confirm clears the token before converting is because the callback proves knowledge of the token, so echoing it back would leak the secret to any later reader of the response.
	payment.Token = ""
	res := dto.PaymentResponse{}
	converter.EntityPaymentToDtoPaymentResponse(payment, &res)
	return res, nil
}

// The reason conflicts are read through the errkit HTTP code instead of error identity is because the repository raises a fresh 409 error per call, so only the tagged code identifies a lost race.
func isPaymentConflict(err error) bool {
	return errkit.GetHTTPError(err).HTTPCode == http.StatusConflict
}
