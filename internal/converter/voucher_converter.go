package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func DtoCreateVoucherRequestToEntityVoucher(req dto.CreateVoucherRequest, voucher *entity.Voucher) {
	voucher.SellerID = req.Actor.OwnerID()
	voucher.PerUserLimit = 1
	voucher.Code = req.Code
	voucher.DiscountType = req.DiscountType
	voucher.DiscountValue = req.DiscountValue
	voucher.MinSpend = req.MinSpend
	voucher.UsageLimit = req.UsageLimit
	if req.PerUserLimit != nil {
		voucher.PerUserLimit = *req.PerUserLimit
	}
	voucher.MaxDiscount = req.MaxDiscount
	if req.StartsAt != nil {
		voucher.StartsAt = *req.StartsAt
	}
	voucher.ExpiresAt = req.ExpiresAt
}

func DtoUpdateVoucherRequestToEntityVoucher(req dto.UpdateVoucherRequest, voucher *entity.Voucher) {
	voucher.Code = req.Code
	voucher.DiscountType = req.DiscountType
	voucher.DiscountValue = req.DiscountValue
	voucher.MinSpend = req.MinSpend
	voucher.UsageLimit = req.UsageLimit
	if req.PerUserLimit != nil {
		voucher.PerUserLimit = *req.PerUserLimit
	}
	voucher.MaxDiscount = req.MaxDiscount
	if req.StartsAt != nil {
		voucher.StartsAt = *req.StartsAt
	}
	voucher.ExpiresAt = req.ExpiresAt
}

func EntityVoucherToDtoVoucherResponse(voucher entity.Voucher, res *dto.VoucherResponse) {
	res.ID = voucher.ID
	res.SellerID = voucher.SellerID
	res.Code = voucher.Code
	res.DiscountType = voucher.DiscountType
	res.DiscountValue = voucher.DiscountValue
	res.MinSpend = voucher.MinSpend
	res.UsageLimit = voucher.UsageLimit
	res.PerUserLimit = voucher.PerUserLimit
	res.UsedCount = voucher.UsedCount
	res.MaxDiscount = voucher.MaxDiscount
	res.StartsAt = voucher.StartsAt
	res.ExpiresAt = voucher.ExpiresAt
	res.CreatedAt = voucher.CreatedAt
	res.UpdatedAt = voucher.UpdatedAt
}
