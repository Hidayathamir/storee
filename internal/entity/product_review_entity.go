package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type ProductReview struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	ProductID  int64     `gorm:"column:product_id"`
	UserID     int64     `gorm:"column:user_id"`
	Rating     int       `gorm:"column:rating"`
	ReviewText string    `gorm:"column:review_text"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (pr *ProductReview) TableName() string {
	return table.ProductReview
}

type ProductReviewList []ProductReview

type ProductReviewStats struct {
	ProductID     int64   `gorm:"column:product_id"`
	AverageRating float64 `gorm:"column:average_rating"`
	ReviewCount   int64   `gorm:"column:review_count"`
}
