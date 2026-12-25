package dto

import (
	"io"
	"time"
)

// SellerProfile is the public seller identity shown on product responses.
type SellerProfile struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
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
	Price         *int64                   `json:"price"`
	AverageRating float64                  `json:"average_rating"`
	ReviewCount   int64                    `json:"review_count"`
	Variants      []ProductVariantResponse `json:"variants"`
	Images        []string                 `json:"images"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
}

const MaxProductImages = 5

type CreateProductRequest struct {
	SellerID    int64    `json:"-"           validate:"required"`
	Name        string   `json:"name"        validate:"required,max=255"`
	Slug        string   `json:"slug"        validate:"required,max=255"`
	Description string   `json:"description" validate:"max=5000"`
	CategoryID  int64    `json:"category_id" validate:"required"`
	Status      string   `json:"status"      validate:"omitempty,oneof=draft active"`
	Images      []string `json:"images"      validate:"max=5"`
}

type UpdateProductRequest struct {
	ID          int64    `json:"-"           validate:"required"`
	Name        string   `json:"name"        validate:"required,max=255"`
	Slug        string   `json:"slug"        validate:"required,max=255"`
	Description string   `json:"description" validate:"max=5000"`
	CategoryID  int64    `json:"category_id" validate:"required"`
	Status      string   `json:"status"      validate:"omitempty,oneof=draft active"`
	Images      []string `json:"images"      validate:"omitempty,max=5"`
}

type GetProductRequest struct {
	ID      int64 `json:"id" validate:"required"`
	IsOwner bool  `json:"-"`
}

type ListProductsRequest struct {
	SellerID   *int64 `json:"seller_id"`
	CategoryID *int64 `json:"category_id"`
	Status     string `json:"status"      validate:"omitempty,oneof=draft active"`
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
	ID int64 `json:"id" validate:"required"`
}

type UploadProductImageRequest struct {
	ProductID   int64     `json:"-" validate:"required"`
	Filename    string    `json:"-"`
	ContentType string    `json:"-"`
	Size        int64     `json:"-"`
	Body        io.Reader `json:"-"`
}
