package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"gorm.io/gorm"
)

type Product struct {
	ID            int64               `gorm:"column:id;primaryKey"`
	SellerID      *int64              `gorm:"column:seller_id"`
	Name          string              `gorm:"column:name"`
	Slug          string              `gorm:"column:slug"`
	Description   string              `gorm:"column:description"`
	CategoryID    int64               `gorm:"column:category_id"`
	Status        string              `gorm:"column:status"`
	WeightGrams   int64               `gorm:"column:weight_grams"`
	RemovedReason string              `gorm:"column:removed_reason;->"`
	RemovedDraft  bool                `gorm:"column:removed_draft;->"`
	SoldCount     int64               `gorm:"column:sold_count;->"`
	CreatedAt     time.Time           `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time           `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt     gorm.DeletedAt      `gorm:"column:deleted_at"`
	Images        []ProductImage      `gorm:"foreignKey:ProductID;references:ID"`
	Variants      []ProductVariant    `gorm:"foreignKey:ProductID;references:ID"`
	MinPrice      *int64              `gorm:"column:min_price;->"`
	Seller        *User               `gorm:"foreignKey:SellerID;references:ID"`
	ReviewStats   *ProductReviewStats `gorm:"-"`
}

func (p *Product) TableName() string {
	return table.Product
}

const (
	ProductStatusDraft  = "draft"
	ProductStatusActive = "active"
	// ProductStatusBanned hides an active product while its seller is banned.
	ProductStatusBanned = "banned"
	// ProductStatusRemoved hides a product that an admin took down. The seller cannot change it.
	ProductStatusRemoved = "removed"
)

type ProductList []Product

type ProductImage struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	ProductID int64     `gorm:"column:product_id"`
	ImageURL  string    `gorm:"column:image_url"`
	Position  int       `gorm:"column:position"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (pi *ProductImage) TableName() string {
	return table.ProductImage
}

type ProductImageList []ProductImage
