package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

type FlashSale struct {
	ID        int64              `gorm:"column:id;primaryKey"`
	SellerID  *int64             `gorm:"column:seller_id"`
	Name      string             `gorm:"column:name"`
	StartsAt  time.Time          `gorm:"column:starts_at"`
	EndsAt    time.Time          `gorm:"column:ends_at"`
	CreatedAt time.Time          `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time          `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt gorm.DeletedAt     `gorm:"column:deleted_at"`
	Variants  []FlashSaleVariant `gorm:"foreignKey:FlashSaleID;references:ID"`
}

func (f *FlashSale) TableName() string {
	return table.FlashSale
}

type FlashSaleList []FlashSale

type FlashSaleVariant struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	FlashSaleID int64     `gorm:"column:flash_sale_id"`
	VariantID   int64     `gorm:"column:variant_id"`
	FlashPrice  int64     `gorm:"column:flash_price"`
	FlashStock  int64     `gorm:"column:flash_stock"`
	FlashUsed   int64     `gorm:"column:flash_used"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (f *FlashSaleVariant) TableName() string {
	return table.FlashSaleVariant
}

type FlashSaleVariantList []FlashSaleVariant
