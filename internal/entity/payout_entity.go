package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// Payout is released money that a seller moved to a bank account. RequestID comes from
// the client, so a request that is sent twice makes one payout.
type Payout struct {
	ID            int64     `gorm:"column:id;primaryKey"`
	SellerID      int64     `gorm:"column:seller_id"`
	RequestID     string    `gorm:"column:request_id"`
	Amount        int64     `gorm:"column:amount"`
	BankName      string    `gorm:"column:bank_name"`
	AccountNumber string    `gorm:"column:account_number"`
	AccountName   string    `gorm:"column:account_name"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (p *Payout) TableName() string {
	return table.Payout
}

type PayoutList []Payout
