package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type Payment struct {
	ID         int64      `gorm:"column:id;primaryKey"`
	CheckoutID int64      `gorm:"column:checkout_id"`
	UserID     int64      `gorm:"column:user_id"`
	Method     string     `gorm:"column:method"`
	Status     string     `gorm:"column:status"`
	Amount     int64      `gorm:"column:amount"`
	Token      string     `gorm:"column:token"`
	PaidAt     *time.Time `gorm:"column:paid_at"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;autoUpdateTime"`
}

func (p *Payment) TableName() string {
	return table.Payment
}

type PaymentList []Payment

const (
	PaymentStatusPending = "pending"
	PaymentStatusPaid    = "paid"
	// PaymentStatusRefunded is a payment that came after its orders ended.
	PaymentStatusRefunded = "refunded"
)
