package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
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
	UsedCount     int64          `gorm:"column:used_count"`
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

type VoucherList []Voucher

const (
	VoucherDiscountAmount  = "amount"
	VoucherDiscountPercent = "percent"
)
