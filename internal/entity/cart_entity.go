package entity

import (
	"slices"
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

type Cart struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (c *Cart) TableName() string {
	return table.Cart
}

type CartItem struct {
	ID        int64           `gorm:"column:id;primaryKey"`
	CartID    int64           `gorm:"column:cart_id"`
	VariantID int64           `gorm:"column:variant_id"`
	Quantity  int64           `gorm:"column:quantity"`
	CreatedAt time.Time       `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time       `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt gorm.DeletedAt  `gorm:"column:deleted_at"`
	Variant   *ProductVariant `gorm:"foreignKey:VariantID;references:ID"`
}

func (ci *CartItem) TableName() string {
	return table.CartItem
}

type CartItemList []CartItem

// Only returns the items with the given IDs, or all items without IDs. It reports false
// when an ID is not in the list.
func (l CartItemList) Only(ids []int64) (CartItemList, bool) {
	if len(ids) == 0 {
		return l, true
	}
	chosen := make(CartItemList, 0, len(ids))
	for _, item := range l {
		if slices.Contains(ids, item.ID) {
			chosen = append(chosen, item)
		}
	}
	return chosen, len(chosen) == len(ids)
}
