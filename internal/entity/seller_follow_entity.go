package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type SellerFollow struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	FollowerID  int64     `gorm:"column:follower_id"`
	FollowingID int64     `gorm:"column:following_id"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (sf *SellerFollow) TableName() string {
	return table.SellerFollow
}

type SellerFollowList []SellerFollow
