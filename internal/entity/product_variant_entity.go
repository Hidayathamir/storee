package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

type ProductVariant struct {
	ID                 int64                  `gorm:"column:id;primaryKey"`
	ProductID          int64                  `gorm:"column:product_id"`
	SKU                string                 `gorm:"column:sku"`
	Price              int64                  `gorm:"column:price"`
	Stock              int64                  `gorm:"column:stock"`
	CreatedAt          time.Time              `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          time.Time              `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt          gorm.DeletedAt         `gorm:"column:deleted_at"`
	Options            []ProductVariantOption `gorm:"foreignKey:VariantID;references:ID"`
	Product            *Product               `gorm:"foreignKey:ProductID;references:ID"`
	FlashSaleLinkID    *int64                 `gorm:"column:flash_sale_link_id;->"`
	FlashSalePriceVal  *int64                 `gorm:"column:flash_sale_price_val;->"`
	FlashSaleAvailable *int64                 `gorm:"column:flash_sale_available;->"`
	FlashSaleEndsAt    *time.Time             `gorm:"column:flash_sale_ends_at;->"`
}

func (pv *ProductVariant) TableName() string {
	return table.ProductVariant
}

type ProductVariantList []ProductVariant

type ProductVariantOption struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	VariantID   int64     `gorm:"column:variant_id"`
	OptionName  string    `gorm:"column:option_name"`
	OptionValue string    `gorm:"column:option_value"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (pvo *ProductVariantOption) TableName() string {
	return table.ProductVariantOption
}

type ProductVariantOptionList []ProductVariantOption

// FlashQuantity returns how many of the units get the flash price. The others have the
// regular price.
func (v *ProductVariant) FlashQuantity(quantity int64) int64 {
	if v.FlashSalePriceVal == nil || v.FlashSaleAvailable == nil {
		return 0
	}
	return max(0, min(quantity, *v.FlashSaleAvailable))
}
