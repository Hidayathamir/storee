package voucherusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Hidayathamir/storee/internal/converter"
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

func (u *VoucherUsecaseImpl) Create(ctx context.Context, req dto.CreateVoucherRequest) (dto.VoucherResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Create")
	}

	req.Code = strings.TrimSpace(req.Code)
	if req.Code == "" {
		err := errkit.SetMessage(errkit.SetCode(errors.New("voucher code is required"), http.StatusBadRequest), "voucher code is required")
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Create")
	}
	if err := validateVoucherRules(req.DiscountType, req.DiscountValue, "voucherusecase.(*VoucherUsecaseImpl).Create"); err != nil {
		return dto.VoucherResponse{}, err
	}

	if err := checkShippingVoucher(req.DiscountType, req.Actor.OwnerID()); err != nil {
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Create")
	}

	voucher := entity.Voucher{}
	converter.DtoCreateVoucherRequestToEntityVoucher(req, &voucher)

	if err := u.VoucherRepository.Create(ctx, u.DB, &voucher); err != nil {
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Create")
	}

	res := dto.VoucherResponse{}
	converter.EntityVoucherToDtoVoucherResponse(voucher, &res)
	return res, nil
}

func (u *VoucherUsecaseImpl) Update(ctx context.Context, req dto.UpdateVoucherRequest) (dto.VoucherResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
	}

	req.Code = strings.TrimSpace(req.Code)
	if req.Code == "" {
		err := errkit.SetMessage(errkit.SetCode(errors.New("voucher code is required"), http.StatusBadRequest), "voucher code is required")
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
	}
	if err := validateVoucherRules(req.DiscountType, req.DiscountValue, "voucherusecase.(*VoucherUsecaseImpl).Update"); err != nil {
		return dto.VoucherResponse{}, err
	}

	voucher := entity.Voucher{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.VoucherRepository.FindByIDForUpdate(ctx, tx, &voucher, req.ID); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		if err := req.Actor.Authorize(voucher.SellerID); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		if voucher.UsedCount > 0 {
			err := errkit.SetMessage(errkit.SetCode(errors.New("voucher already redeemed"), http.StatusConflict), "voucher already redeemed")
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		if err := checkShippingVoucher(req.DiscountType, voucher.SellerID); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		converter.DtoUpdateVoucherRequestToEntityVoucher(req, &voucher)
		if err := u.VoucherRepository.Update(ctx, tx, &voucher); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		return nil
	})
	if err != nil {
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
	}

	res := dto.VoucherResponse{}
	converter.EntityVoucherToDtoVoucherResponse(voucher, &res)
	return res, nil
}

func (u *VoucherUsecaseImpl) Delete(ctx context.Context, req dto.DeleteVoucherRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Delete")
	}

	voucher := entity.Voucher{}
	if err := u.VoucherRepository.FindByID(ctx, u.DB, &voucher, req.ID); err != nil {
		return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Delete")
	}
	if err := req.Actor.Authorize(voucher.SellerID); err != nil {
		return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Delete")
	}

	if err := u.VoucherRepository.Delete(ctx, u.DB, &voucher); err != nil {
		return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Delete")
	}
	return nil
}

func (u *VoucherUsecaseImpl) GetByID(ctx context.Context, req dto.GetVoucherRequest) (dto.VoucherResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).GetByID")
	}

	voucher := entity.Voucher{}
	if err := u.VoucherRepository.FindByID(ctx, u.DB, &voucher, req.ID); err != nil {
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).GetByID")
	}

	res := dto.VoucherResponse{}
	converter.EntityVoucherToDtoVoucherResponse(voucher, &res)
	return res, nil
}

func (u *VoucherUsecaseImpl) List(ctx context.Context, req dto.ListVouchersRequest) (dto.ListVouchersResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListVouchersResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).List")
	}

	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return dto.ListVouchersResponse{}, errkit.AddFuncName(derr, "voucherusecase.(*VoucherUsecaseImpl).List")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	voucherList := entity.VoucherList{}
	if err := u.VoucherRepository.FindPage(ctx, u.DB, &voucherList, req.SellerID, cursor, hasCursor, limit+1); err != nil {
		return dto.ListVouchersResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).List")
	}

	hasMore := len(voucherList) > limit
	if hasMore {
		voucherList = voucherList[:limit]
	}

	items := make([]dto.VoucherResponse, 0, len(voucherList))
	for _, voucher := range voucherList {
		res := dto.VoucherResponse{}
		converter.EntityVoucherToDtoVoucherResponse(voucher, &res)
		items = append(items, res)
	}

	nextCursor := ""
	if hasMore && len(voucherList) > 0 {
		last := voucherList[len(voucherList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return dto.ListVouchersResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

func validateVoucherRules(discountType string, discountValue int64, caller string) error {
	if discountValue < 1 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("discount value must be positive"), http.StatusBadRequest), "discount value must be positive")
		return errkit.AddFuncName(err, caller)
	}
	if discountType == entity.VoucherDiscountPercent && discountValue > 100 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("percent discount must not exceed 100"), http.StatusBadRequest), "percent discount must not exceed 100")
		return errkit.AddFuncName(err, caller)
	}
	return nil
}

// checkShippingVoucher lets only the platform give free shipping, because the seller
// does not get the shipping cost.
func checkShippingVoucher(discountType string, sellerID *int64) error {
	if discountType != entity.VoucherDiscountShipping || sellerID == nil {
		return nil
	}
	const message = "only an admin can make a free shipping voucher"
	err := errkit.SetMessage(errkit.SetCode(errors.New(message), http.StatusForbidden), message)
	return errkit.AddFuncName(err, "voucherusecase.checkShippingVoucher")
}
