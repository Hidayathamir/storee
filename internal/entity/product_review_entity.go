package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

type ProductReview struct {
	ID              int64                `gorm:"column:id;primaryKey"`
	ProductID       int64                `gorm:"column:product_id"`
	UserID          int64                `gorm:"column:user_id"`
	Rating          int                  `gorm:"column:rating"`
	ReviewText      string               `gorm:"column:review_text"`
	SellerReply     string               `gorm:"column:seller_reply"`
	SellerRepliedAt *time.Time           `gorm:"column:seller_replied_at"`
	Photos          []ProductReviewPhoto `gorm:"foreignKey:ReviewID"`
	CreatedAt       time.Time            `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time            `gorm:"column:updated_at;autoUpdateTime"`
}

func (pr *ProductReview) TableName() string {
	return table.ProductReview
}

type ProductReviewList []ProductReview

// ProductReviewPhoto is one photo of a review. PhotoKey names the file in the storage.
type ProductReviewPhoto struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	ReviewID  int64     `gorm:"column:review_id"`
	PhotoKey  string    `gorm:"column:photo_key"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (p *ProductReviewPhoto) TableName() string {
	return table.ProductReviewPhoto
}

type ProductReviewStats struct {
	ProductID     int64   `gorm:"column:product_id"`
	AverageRating float64 `gorm:"column:average_rating"`
	ReviewCount   int64   `gorm:"column:review_count"`
}
