package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

type Address struct {
	ID            int64          `gorm:"column:id;primaryKey"`
	UserID        int64          `gorm:"column:user_id"`
	RecipientName string         `gorm:"column:recipient_name"`
	Phone         string         `gorm:"column:phone"`
	Label         string         `gorm:"column:label"`
	Province      string         `gorm:"column:province"`
	City          string         `gorm:"column:city"`
	District      string         `gorm:"column:district"`
	PostalCode    string         `gorm:"column:postal_code"`
	Detail        string         `gorm:"column:detail"`
	IsDefault     bool           `gorm:"column:is_default"`
	CreatedAt     time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at"                index:""`
}

func (a *Address) TableName() string {
	return table.Address
}

type AddressList []Address
