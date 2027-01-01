package dto

import (
	"io"
	"time"
)

// SellerProfile is the public seller identity shown on product responses.
// SellerProfile has Banned only in the public profile of a user.
type SellerProfile struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Banned    bool   `json:"banned,omitempty"`
}

// ShopResponse is the public page of a shop. A banned shop has only its name.
type ShopResponse struct {
	SellerProfile
	Bio           string     `json:"bio"`
	JoinedAt      *time.Time `json:"joined_at"`
	ProductCount  int64      `json:"product_count"`
	FollowerCount int64      `json:"follower_count"`
	ReviewCount   int64      `json:"review_count"`
	AverageRating float64    `json:"average_rating"`
}

type ProductResponse struct {
	ID            int64                    `json:"id"`
	SellerID      *int64                   `json:"seller_id"`
	Seller        *SellerProfile           `json:"seller"`
	Name          string                   `json:"name"`
	Slug          string                   `json:"slug"`
	Description   string                   `json:"description"`
	CategoryID    int64                    `json:"category_id"`
	Status        string                   `json:"status"`
	WeightGrams   int64                    `json:"weight_grams"`
	Price         *int64                   `json:"price"`
	AverageRating float64                  `json:"average_rating"`
	ReviewCount   int64                    `json:"review_count"`
	RemovedReason string                   `json:"removed_reason,omitempty"`
	SoldCount     int64                    `json:"sold_count"`
	Variants      []ProductVariantResponse `json:"variants"`
	Images        []string                 `json:"images"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
}

const MaxProductImages = 5

// CreateProductRequest creates a product. Without WeightGrams it weighs 1 kg.
type CreateProductRequest struct {
	SellerID    int64    `json:"-"            validate:"required"`
	Name        string   `json:"name"         validate:"required,max=255"`
	Slug        string   `json:"slug"         validate:"required,max=255"`
	Description string   `json:"description"  validate:"max=5000"`
	CategoryID  int64    `json:"category_id"  validate:"required"`
	Status      string   `json:"status"       validate:"omitempty,oneof=draft active"`
	WeightGrams int64    `json:"weight_grams" validate:"omitempty,min=1,max=100000"`
	Images      []string `json:"images"       validate:"max=5"`
}

// UpdateProductRequest changes a product. Without WeightGrams the weight stays the same.
type UpdateProductRequest struct {
	Actor       Actor    `json:"-"`
	ID          int64    `json:"-"            validate:"required"`
	Name        string   `json:"name"         validate:"required,max=255"`
	Slug        string   `json:"slug"         validate:"required,max=255"`
	Description string   `json:"description"  validate:"max=5000"`
	CategoryID  int64    `json:"category_id"  validate:"required"`
	Status      string   `json:"status"       validate:"omitempty,oneof=draft active"`
	WeightGrams int64    `json:"weight_grams" validate:"omitempty,min=1,max=100000"`
	Images      []string `json:"images"       validate:"omitempty,max=5"`
}

type GetProductRequest struct {
	ID    int64 `json:"id" validate:"required"`
	Actor Actor `json:"-"`
}

type ListProductsRequest struct {
	SellerID   *int64 `json:"seller_id"`
	CategoryID *int64 `json:"category_id"`
	Status     string `json:"status"      validate:"omitempty,oneof=draft active"`
	OnSale     bool   `json:"on_sale"`
	Cursor     string `json:"cursor"`
	Limit      int    `json:"limit"       validate:"min=0"`
	IsOwner    bool   `json:"-"`
}

type ListProductsResponse struct {
	Items      []ProductResponse `json:"items"`
	NextCursor string            `json:"next_cursor"`
	HasMore    bool              `json:"has_more"`
}

type DeleteProductRequest struct {
	Actor Actor `json:"-"`
	ID    int64 `json:"id" validate:"required"`
}

type UploadProductImageRequest struct {
	Actor       Actor     `json:"-"`
	ProductID   int64     `json:"-" validate:"required"`
	Filename    string    `json:"-"`
	ContentType string    `json:"-"`
	Size        int64     `json:"-"`
	Body        io.Reader `json:"-"`
}

const (
	DeleteProductImageByID  = "id"
	DeleteProductImageByURL = "url"
)

// DeleteProductImageRequest removes one gallery image. Exactly one of
// ImageID or ImageURL selects the target row.
type DeleteProductImageRequest struct {
	Actor     Actor  `json:"-"`
	ProductID int64  `json:"-"         validate:"required"`
	ImageID   int64  `json:"image_id"  validate:"omitempty,min=0"`
	ImageURL  string `json:"image_url" validate:"omitempty,max=2048"`
	Selector  string `json:"-"         validate:"required,oneof=id url"`
}
