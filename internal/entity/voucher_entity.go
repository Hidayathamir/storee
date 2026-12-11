package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

type Voucher struct {
	ID            int64          `gorm:"column:id;primaryKey"`
	Code          string         `gorm:"column:code"`
	DiscountType  string         `gorm:"column:discount_type"`
	DiscountValue int64          `gorm:"column:discount_value"`
	MinSpend      int64          `gorm:"column:min_spend"`
	UsageLimit    int64          `gorm:"column:usage_limit"`
	UsedCount     int64          `gorm:"column:used_count"`
	ExpiresAt     time.Time      `gorm:"column:expires_at"`
	CreatedAt     time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (v *Voucher) TableName() string {
	return table.Voucher
}

type VoucherList []Voucher

const (
	VoucherDiscountAmount  = "amount"
	VoucherDiscountPercent = "percent"
)
