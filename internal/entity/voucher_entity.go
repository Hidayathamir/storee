package entity

import (
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

type Voucher struct {
	ID            int64          `gorm:"column:id;primaryKey"`
	SellerID      *int64         `gorm:"column:seller_id"`
	Code          string         `gorm:"column:code"`
	DiscountType  string         `gorm:"column:discount_type"`
	DiscountValue int64          `gorm:"column:discount_value"`
	MinSpend      int64          `gorm:"column:min_spend"`
	UsageLimit    int64          `gorm:"column:usage_limit"`
	PerUserLimit  int64          `gorm:"column:per_user_limit"`
	MaxDiscount   int64          `gorm:"column:max_discount"`
	UsedCount     int64          `gorm:"column:used_count"`
	StartsAt      time.Time      `gorm:"column:starts_at"`
	ExpiresAt     time.Time      `gorm:"column:expires_at"`
	CreatedAt     time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (v *Voucher) TableName() string {
	return table.Voucher
}

// EligibleSubtotal returns the part of a cart that the voucher discounts: all of
// it for a platform voucher, only the seller's own items for a shop voucher.
func (v *Voucher) EligibleSubtotal(subtotal int64, bySeller map[int64]int64) (int64, bool) {
	if v.SellerID == nil {
		return subtotal, true
	}
	eligible, ok := bySeller[*v.SellerID]
	return eligible, ok
}

// CheckUse returns the part of the cart that the voucher discounts, or tells why the
// buyer cannot use it. Used is how often this buyer used it before. Shipping is true
// when the buyer gave the code as a free shipping voucher.
func (v *Voucher) CheckUse(now time.Time, used int64, shipping bool, subtotal int64, bySeller map[int64]int64) (int64, error) {
	eligible, ok := v.EligibleSubtotal(subtotal, bySeller)
	code, message := http.StatusBadRequest, ""
	switch {
	case shipping && v.DiscountType != VoucherDiscountShipping:
		message = "this is not a free shipping voucher"
	case !shipping && v.DiscountType == VoucherDiscountShipping:
		message = "this is a free shipping voucher"
	case v.StartsAt.After(now):
		message = "voucher not started"
	case !v.ExpiresAt.After(now):
		message = "voucher expired"
	case v.UsageLimit > 0 && v.UsedCount >= v.UsageLimit:
		code, message = http.StatusConflict, "voucher exhausted"
	case v.PerUserLimit > 0 && used >= v.PerUserLimit:
		code, message = http.StatusConflict, "voucher already used"
	case !ok:
		message = "voucher is for another shop"
	case eligible < v.MinSpend:
		message = "voucher minimum spend not met"
	default:
		return eligible, nil
	}
	err := errkit.SetMessage(errkit.SetCode(errors.New(message), code), message)
	return 0, errkit.AddFuncName(err, "entity.(*Voucher).CheckUse")
}

// Discount returns the money that the voucher takes off this part of a cart. A percent
// voucher can have a maximum. The discount is never more than the goods cost.
func (v *Voucher) Discount(eligible int64) int64 {
	discount := v.DiscountValue
	if v.DiscountType == VoucherDiscountPercent {
		// The reason the division comes first is because eligible * DiscountValue can exceed int64.
		discount = eligible/100*v.DiscountValue + eligible%100*v.DiscountValue/100
		if v.MaxDiscount > 0 {
			discount = min(discount, v.MaxDiscount)
		}
	}
	return max(0, min(discount, eligible))
}

type VoucherList []Voucher

const (
	VoucherDiscountAmount   = "amount"
	VoucherDiscountPercent  = "percent"
	VoucherDiscountShipping = "shipping"
)
