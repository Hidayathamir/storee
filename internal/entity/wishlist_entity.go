package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type WishlistItem struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	ProductID int64     `gorm:"column:product_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (wi *WishlistItem) TableName() string {
	return table.WishlistItem
}

type WishlistItemList []WishlistItem
