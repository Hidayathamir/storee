package payoutusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

// Balance adds the money of the seller's orders and subtracts the payouts.
func (u *PayoutUsecaseImpl) Balance(ctx context.Context, sellerID int64) (dto.SellerBalanceResponse, error) {
	held, err := u.OrderRepository.SumSellerAmount(ctx, u.DB, sellerID, []string{entity.OrderStatusPaid, entity.OrderStatusShipped, entity.OrderStatusReturnRequested, entity.OrderStatusReturnDisputed})
	if err != nil {
		return dto.SellerBalanceResponse{}, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Balance")
	}
	released, paidOut, err := u.released(ctx, u.DB, sellerID)
	if err != nil {
		return dto.SellerBalanceResponse{}, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Balance")
	}
	return dto.SellerBalanceResponse{Held: held, Released: released, PaidOut: paidOut, Available: released - paidOut}, nil
}

// released returns the money of the completed orders, and the part that was paid out.
func (u *PayoutUsecaseImpl) released(ctx context.Context, db *gorm.DB, sellerID int64) (released int64, paidOut int64, err error) {
	// The reason the payouts are read first is because an order that completes in between can then only make the result larger.
	paidOut, err = u.PayoutRepository.SumBySellerID(ctx, db, sellerID)
	if err != nil {
		return 0, 0, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).released")
	}
	released, err = u.OrderRepository.SumSellerAmount(ctx, db, sellerID, []string{entity.OrderStatusCompleted})
	if err != nil {
		return 0, 0, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).released")
	}
	return released, paidOut, nil
}

// Create records a payout of at most the available money. No bank gets a request.
func (u *PayoutUsecaseImpl) Create(ctx context.Context, req dto.CreatePayoutRequest) (dto.PayoutResponse, error) {
	req.BankName, req.AccountName = strings.TrimSpace(req.BankName), strings.TrimSpace(req.AccountName)
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.PayoutResponse{}, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Create")
	}
	payout := entity.Payout{
		SellerID:      req.SellerID,
		RequestID:     req.RequestID,
		Amount:        req.Amount,
		BankName:      req.BankName,
		AccountNumber: req.AccountNumber,
		AccountName:   req.AccountName,
	}
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		// The reason the seller is locked is because two payouts at the same time could otherwise both use the same money.
		if err := u.UserRepository.FindByIDForUpdate(ctx, tx, &entity.User{}, req.SellerID); err != nil {
			return errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Create")
		}
		existing := entity.PayoutList{}
		if err := u.PayoutRepository.FindByRequestID(ctx, tx, &existing, req.SellerID, req.RequestID); err != nil {
			return errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Create")
		}
		if len(existing) > 0 {
			payout = existing[0]
			return nil
		}
		if req.FromPayoutID != 0 {
			earlier := entity.Payout{}
			if err := u.PayoutRepository.FindByIDAndSellerID(ctx, tx, &earlier, req.FromPayoutID, req.SellerID); err != nil {
				return errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Create")
			}
			payout.BankName, payout.AccountNumber, payout.AccountName = earlier.BankName, earlier.AccountNumber, earlier.AccountName
		}
		released, paidOut, err := u.released(ctx, tx, req.SellerID)
		if err != nil {
			return errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Create")
		}
		if req.Amount > released-paidOut {
			const message = "the amount is more than your available balance"
			err := errkit.SetMessage(errkit.SetCode(errors.New(message), http.StatusConflict), message)
			return errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Create")
		}
		if err := u.PayoutRepository.Create(ctx, tx, &payout); err != nil {
			return errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.PayoutResponse{}, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).Create")
	}
	return payoutResponse(payout), nil
}

func (u *PayoutUsecaseImpl) List(ctx context.Context, req dto.ListPayoutsRequest) (dto.ListPayoutsResponse, error) {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListPayoutsResponse{}, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).List")
	}
	cursor, hasCursor, err := pagination.Decode(req.Cursor)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListPayoutsResponse{}, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).List")
	}
	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	limit = min(limit, maxListLimit)

	list := entity.PayoutList{}
	if err := u.PayoutRepository.FindPageBySellerID(ctx, u.DB, &list, req.SellerID, cursor, hasCursor, limit+1); err != nil {
		return dto.ListPayoutsResponse{}, errkit.AddFuncName(err, "payoutusecase.(*PayoutUsecaseImpl).List")
	}
	res := dto.ListPayoutsResponse{Items: []dto.PayoutResponse{}, HasMore: len(list) > limit}
	if res.HasMore {
		list = list[:limit]
		last := list[limit-1]
		res.NextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	for _, payout := range list {
		res.Items = append(res.Items, payoutResponse(payout))
	}
	return res, nil
}

func payoutResponse(payout entity.Payout) dto.PayoutResponse {
	return dto.PayoutResponse{
		ID:            payout.ID,
		Amount:        payout.Amount,
		BankName:      payout.BankName,
		AccountEnding: payout.AccountNumber[max(0, len(payout.AccountNumber)-4):],
		AccountName:   payout.AccountName,
		CreatedAt:     payout.CreatedAt,
	}
}
