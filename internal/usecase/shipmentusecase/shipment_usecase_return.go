package shipmentusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/sweepkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

// RequestReturn stops the completion of a shipped order. The seller then agrees
// or disputes, and without an answer in time the buyer gets the refund.
func (u *ShipmentUsecaseImpl) RequestReturn(ctx context.Context, req dto.RequestReturnRequest) (dto.ReturnResponse, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).RequestReturn"
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ReturnResponse{}, errkit.AddFuncName(err, caller)
	}

	ret := entity.OrderReturn{OrderID: req.OrderID, Reason: req.Reason, Detail: req.Detail}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		order := entity.Order{}
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, req.OrderID); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		if order.UserID != req.UserID {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
			return errkit.AddFuncName(err, caller)
		}
		if order.Status != entity.OrderStatusShipped {
			// The reason a completed order is refused is because the seller already has the money.
			return errkit.AddFuncName(errReturnClosed(), caller)
		}
		order.ExpiresAt = time.Now().Add(u.Config.GetOrderReturnAnswer())
		if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusReturnRequested); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		if err := u.OrderRepository.CreateReturn(ctx, tx, &ret); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		if err := u.send(ctx, tx, order, "", dto.OrderEventSellerReturnRequested); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		return nil
	})
	if err != nil {
		return dto.ReturnResponse{}, errkit.AddFuncName(err, caller)
	}

	res := dto.ReturnResponse{}
	converter.EntityOrderReturnToDtoReturnResponse(ret, &res)
	return res, nil
}

// DisputeReturn is the seller's no to a return request. An admin then decides.
func (u *ShipmentUsecaseImpl) DisputeReturn(ctx context.Context, req dto.DisputeReturnRequest) (dto.ReturnResponse, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).DisputeReturn"
	req.Note = strings.TrimSpace(req.Note)
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ReturnResponse{}, errkit.AddFuncName(err, caller)
	}

	return u.answerReturn(ctx, req.OrderID, func(tx *gorm.DB, order *entity.Order) (entity.OrderReturn, error) {
		if _, err := u.returnRole(ctx, tx, req.Actor, *order); err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		if order.Status != entity.OrderStatusReturnRequested {
			return entity.OrderReturn{}, errkit.AddFuncName(errReturnClosed(), caller)
		}
		if err := u.OrderRepository.UpdateStatus(ctx, tx, order, entity.OrderStatusReturnDisputed); err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		ret, err := u.saveReturn(ctx, tx, order.ID, func(ret *entity.OrderReturn) { ret.SellerNote = req.Note })
		if err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		if err := u.send(ctx, tx, *order, dto.OrderEventReturnDisputed, ""); err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		return ret, nil
	})
}

// ApproveReturn refunds the buyer. The seller may do it at any time, and an admin
// too.
func (u *ShipmentUsecaseImpl) ApproveReturn(ctx context.Context, req dto.DecideReturnRequest) (dto.ReturnResponse, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).ApproveReturn"
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ReturnResponse{}, errkit.AddFuncName(err, caller)
	}

	return u.answerReturn(ctx, req.OrderID, func(tx *gorm.DB, order *entity.Order) (entity.OrderReturn, error) {
		isSeller, err := u.returnRole(ctx, tx, req.Actor, *order)
		if err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		if !isReturnOpen(*order) {
			return entity.OrderReturn{}, errkit.AddFuncName(errReturnClosed(), caller)
		}
		if !isSeller {
			if err := u.saveAdminNote(ctx, tx, order.ID, req.Note); err != nil {
				return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
			}
		}
		ret, err := u.refundTx(ctx, tx, order)
		if err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		return ret, nil
	})
}

// RejectReturn completes a disputed order, so the seller gets the money. Only an
// admin who is not a party of the order may do it.
func (u *ShipmentUsecaseImpl) RejectReturn(ctx context.Context, req dto.DecideReturnRequest) (dto.ReturnResponse, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).RejectReturn"
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ReturnResponse{}, errkit.AddFuncName(err, caller)
	}

	return u.answerReturn(ctx, req.OrderID, func(tx *gorm.DB, order *entity.Order) (entity.OrderReturn, error) {
		isSeller, err := u.returnRole(ctx, tx, req.Actor, *order)
		if err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		if isSeller {
			err := errkit.SetMessage(errkit.SetCode(errors.New("an admin must decide this"), http.StatusForbidden), "an admin must decide this")
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		if order.Status != entity.OrderStatusReturnDisputed {
			return entity.OrderReturn{}, errkit.AddFuncName(errReturnClosed(), caller)
		}
		if err := u.saveAdminNote(ctx, tx, order.ID, req.Note); err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		shipment := entity.Shipment{}
		if err := u.ShipmentRepository.FindByOrderIDForUpdate(ctx, tx, &shipment, order.ID); err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		if err := u.completeTx(ctx, tx, order, &shipment, dto.OrderEventReturnRejected); err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		ret := entity.OrderReturn{}
		if err := u.OrderRepository.FindReturnByOrderID(ctx, tx, &ret, order.ID); err != nil {
			return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
		}
		return ret, nil
	})
}

// CompleteDue completes shipped orders for which the buyer did nothing in time.
func (u *ShipmentUsecaseImpl) CompleteDue(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	return u.sweep(ctx, "complete due", entity.OrderStatusShipped, now, limit, excludeIDs, func(tx *gorm.DB, order *entity.Order) error {
		shipment := entity.Shipment{}
		if err := u.ShipmentRepository.FindByOrderIDForUpdate(ctx, tx, &shipment, order.ID); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).CompleteDue")
		}
		return u.completeTx(ctx, tx, order, &shipment, entity.OrderStatusCompleted)
	})
}

// RefundDue refunds return requests that the seller did not answer in time.
func (u *ShipmentUsecaseImpl) RefundDue(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	return u.sweep(ctx, "refund due", entity.OrderStatusReturnRequested, now, limit, excludeIDs, func(tx *gorm.DB, order *entity.Order) error {
		_, err := u.refundTx(ctx, tx, order)
		return err
	})
}

// DisputeOfBannedSellers gives the open return requests of banned sellers to an admin,
// because these sellers cannot log in to answer.
func (u *ShipmentUsecaseImpl) DisputeOfBannedSellers(ctx context.Context, _ time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).DisputeOfBannedSellers"
	var ids []int64
	if err := u.OrderRepository.FindIDsOfBannedSellers(ctx, u.DB, &ids, entity.OrderStatusReturnRequested, limit, excludeIDs); err != nil {
		return 0, 0, nil, errkit.AddFuncName(err, caller)
	}
	done, failedIDs := sweepkit.Each(ctx, "dispute of banned sellers", ids, func(id int64) (bool, error) {
		changed := false
		err := u.DB.Transaction(func(tx *gorm.DB) error {
			order := entity.Order{}
			if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, id); err != nil {
				return errkit.AddFuncName(err, caller)
			}
			if order.Status != entity.OrderStatusReturnRequested {
				return nil
			}
			// The reason the ban is checked again is because an admin can remove it while this batch runs.
			banned := false
			if err := u.ProductRepository.LockSeller(ctx, tx, &banned, *order.SellerID); err != nil {
				return errkit.AddFuncName(err, caller)
			}
			if !banned {
				return nil
			}
			if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusReturnDisputed); err != nil {
				return errkit.AddFuncName(err, caller)
			}
			if err := u.send(ctx, tx, order, dto.OrderEventReturnEscalated, ""); err != nil {
				return errkit.AddFuncName(err, caller)
			}
			changed = true
			return nil
		})
		return changed && err == nil, err
	})
	return len(ids), done, failedIDs, nil
}

// sweep runs step on each locked order in status with a deadline before now.
func (u *ShipmentUsecaseImpl) sweep(ctx context.Context, name string, status string, now time.Time, limit int, excludeIDs []int64, step func(tx *gorm.DB, order *entity.Order) error) (int, int, []int64, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).sweep"
	var ids []int64
	if err := u.OrderRepository.FindDueIDs(ctx, u.DB, &ids, status, now, limit, excludeIDs); err != nil {
		return 0, 0, nil, errkit.AddFuncName(err, caller)
	}
	done, failedIDs := sweepkit.Each(ctx, name, ids, func(id int64) (bool, error) {
		changed := false
		err := u.DB.Transaction(func(tx *gorm.DB) error {
			order := entity.Order{}
			if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, id); err != nil {
				return errkit.AddFuncName(err, caller)
			}
			if order.Status != status || now.Before(order.ExpiresAt) {
				// The reason this is not an error is because the buyer or the seller was faster than the sweep.
				return nil
			}
			changed = true
			return step(tx, &order)
		})
		return changed && err == nil, err
	})
	return len(ids), done, failedIDs, nil
}

// answerReturn runs step on the locked order and returns the changed request.
func (u *ShipmentUsecaseImpl) answerReturn(ctx context.Context, orderID int64, step func(tx *gorm.DB, order *entity.Order) (entity.OrderReturn, error)) (dto.ReturnResponse, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).answerReturn"
	ret := entity.OrderReturn{}
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		order := entity.Order{}
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, orderID); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		var err error
		ret, err = step(tx, &order)
		return err
	})
	if err != nil {
		return dto.ReturnResponse{}, errkit.AddFuncName(err, caller)
	}

	res := dto.ReturnResponse{}
	converter.EntityOrderReturnToDtoReturnResponse(ret, &res)
	return res, nil
}

// refundTx gives the money of a locked order back and ends its return request.
// The stock stays as it is, because only the seller knows whether the goods can be
// sold again.
func (u *ShipmentUsecaseImpl) refundTx(ctx context.Context, tx *gorm.DB, order *entity.Order) (entity.OrderReturn, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).refundTx"
	ret, err := u.saveReturn(ctx, tx, order.ID, func(ret *entity.OrderReturn) { ret.Decision = entity.ReturnDecisionApproved })
	if err != nil {
		return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
	}
	if err := u.OrderRepository.UpdateStatus(ctx, tx, order, entity.OrderStatusRefunded); err != nil {
		return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
	}
	refund := entity.Refund{OrderID: order.ID, UserID: order.UserID, Amount: order.Total, Reason: entity.RefundReasonReturned}
	if err := u.OrderRepository.CreateRefund(ctx, tx, &refund); err != nil {
		return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
	}
	if err := u.send(ctx, tx, *order, dto.OrderEventRefunded, dto.OrderEventSellerRefunded); err != nil {
		return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
	}
	return ret, nil
}

func (u *ShipmentUsecaseImpl) saveReturn(ctx context.Context, tx *gorm.DB, orderID int64, change func(ret *entity.OrderReturn)) (entity.OrderReturn, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).saveReturn"
	ret := entity.OrderReturn{}
	if err := u.OrderRepository.FindReturnByOrderID(ctx, tx, &ret, orderID); err != nil {
		return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
	}
	change(&ret)
	if err := u.OrderRepository.UpdateReturn(ctx, tx, &ret); err != nil {
		return entity.OrderReturn{}, errkit.AddFuncName(err, caller)
	}
	return ret, nil
}

// saveAdminNote keeps the reason of an admin, because the buyer and the seller must
// know why the money went to the other side.
func (u *ShipmentUsecaseImpl) saveAdminNote(ctx context.Context, tx *gorm.DB, orderID int64, note string) error {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).saveAdminNote"
	note = strings.TrimSpace(note)
	if note == "" {
		err := errkit.SetMessage(errkit.SetCode(errors.New("give a reason for the decision"), http.StatusBadRequest), "give a reason for the decision")
		return errkit.AddFuncName(err, caller)
	}
	if _, err := u.saveReturn(ctx, tx, orderID, func(ret *entity.OrderReturn) { ret.AdminNote = note }); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	return nil
}

// returnRole reports whether the actor answers a return request as a seller of the
// order. An admin answers as the platform, but not for their own purchase.
func (u *ShipmentUsecaseImpl) returnRole(ctx context.Context, tx *gorm.DB, actor dto.Actor, order entity.Order) (bool, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).returnRole"
	itemList := entity.OrderItemList{}
	if err := u.OrderRepository.FindItemsByOrderID(ctx, tx, &itemList, order.ID); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	for _, item := range itemList {
		if item.SellerID != nil && *item.SellerID == actor.UserID {
			return true, nil
		}
	}
	if !actor.IsAdmin || actor.UserID == order.UserID {
		err := errkit.SetMessage(errkit.SetCode(errors.New("only the owning seller may do this"), http.StatusForbidden), "only the owning seller may do this")
		return false, errkit.AddFuncName(err, caller)
	}
	return false, nil
}

func isReturnOpen(order entity.Order) bool {
	return order.Status == entity.OrderStatusReturnRequested || order.Status == entity.OrderStatusReturnDisputed
}

func errReturnClosed() error {
	return errkit.SetMessage(errkit.SetCode(errors.New("order cannot be returned"), http.StatusConflict), "order cannot be returned")
}
