package voucherusecase

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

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

	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.DiscountType != entity.VoucherDiscountPercent {
		req.MaxDiscount = 0
	}
	if err := checkShippingVoucher(req.DiscountType, req.Actor.OwnerID()); err != nil {
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Create")
	}
	if req.StartsAt == nil {
		now := time.Now()
		req.StartsAt = &now
	}
	voucher := entity.Voucher{}
	converter.DtoCreateVoucherRequestToEntityVoucher(req, &voucher)
	if err := checkVoucher(voucher); err != nil {
		return dto.VoucherResponse{}, errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Create")
	}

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

	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.DiscountType != entity.VoucherDiscountPercent {
		req.MaxDiscount = 0
	}
	voucher := entity.Voucher{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.VoucherRepository.FindByIDForUpdate(ctx, tx, &voucher, req.ID); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		if err := req.Actor.Authorize(voucher.SellerID); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		if err := checkShippingVoucher(req.DiscountType, voucher.SellerID); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		before := voucher
		converter.DtoUpdateVoucherRequestToEntityVoucher(req, &voucher)
		if err := checkVoucher(voucher); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
		if err := checkUsedVoucher(before, voucher); err != nil {
			return errkit.AddFuncName(err, "voucherusecase.(*VoucherUsecaseImpl).Update")
		}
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

// ListOfShop returns the vouchers of a shop that work now, for its visitors.
func (u *VoucherUsecaseImpl) ListOfShop(ctx context.Context, req dto.ListShopVouchersRequest) (dto.ListVouchersResponse, error) {
	const site = "voucherusecase.(*VoucherUsecaseImpl).ListOfShop"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return dto.ListVouchersResponse{}, errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	vouchers := entity.VoucherList{}
	if err := u.VoucherRepository.FindRunning(ctx, u.DB, &vouchers, req.SellerID, time.Now(), defaultListLimit); err != nil {
		return dto.ListVouchersResponse{}, errkit.AddFuncName(err, site)
	}
	items := make([]dto.VoucherResponse, len(vouchers))
	for i, voucher := range vouchers {
		converter.EntityVoucherToDtoVoucherResponse(voucher, &items[i])
	}
	return dto.ListVouchersResponse{Items: items}, nil
}

func failure(code int, message string) error {
	return errkit.SetMessage(errkit.SetCode(errors.New(message), code), message)
}

// voucherCode has no spaces, because buyers type the code at the checkout.
var voucherCode = regexp.MustCompile(`^[A-Z0-9]+$`)

// checkVoucher checks the rules of a voucher that the seller or an admin wants to save.
func checkVoucher(voucher entity.Voucher) error {
	message := ""
	switch {
	case !voucherCode.MatchString(voucher.Code):
		message = "a voucher code has only letters and digits"
	case voucher.DiscountValue < 1:
		message = "discount value must be positive"
	case voucher.DiscountType == entity.VoucherDiscountPercent && voucher.DiscountValue > 100:
		message = "percent discount must not exceed 100"
	case !voucher.ExpiresAt.After(time.Now()):
		message = "the voucher must end in the future"
	case !voucher.ExpiresAt.After(voucher.StartsAt):
		message = "the voucher must end after it starts"
	default:
		return nil
	}
	return errkit.AddFuncName(failure(http.StatusBadRequest, message), "voucherusecase.checkVoucher")
}

// checkUsedVoucher lets a voucher that buyers used change only its limit and its end,
// because the buyers already saw the other rules.
func checkUsedVoucher(before entity.Voucher, after entity.Voucher) error {
	if before.UsedCount == 0 {
		return nil
	}
	if after.UsageLimit > 0 && after.UsageLimit < before.UsedCount {
		return errkit.AddFuncName(failure(http.StatusBadRequest, "the voucher was already used more often"), "voucherusecase.checkUsedVoucher")
	}
	sameStart := before.StartsAt.Equal(after.StartsAt)
	before.UsageLimit, before.ExpiresAt, before.StartsAt = after.UsageLimit, after.ExpiresAt, after.StartsAt
	if !sameStart || before != after {
		return errkit.AddFuncName(failure(http.StatusConflict, "voucher already redeemed"), "voucherusecase.checkUsedVoucher")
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
