package dto

import "time"

type ProductReviewResponse struct {
	ID         int64     `json:"id"`
	ProductID  int64     `json:"product_id"`
	UserID     int64     `json:"user_id"`
	Rating     int       `json:"rating"`
	ReviewText string    `json:"review_text"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateProductReviewRequest struct {
	ProductID  int64  `json:"-"           validate:"required"`
	UserID     int64  `json:"-"           validate:"required"`
	Rating     int    `json:"rating"      validate:"required,min=1,max=5"`
	ReviewText string `json:"review_text" validate:"max=2000"`
}

type UpdateProductReviewRequest struct {
	ID         int64  `json:"-"           validate:"required"`
	ProductID  int64  `json:"-"           validate:"required"`
	UserID     int64  `json:"-"           validate:"required"`
	Rating     int    `json:"rating"      validate:"required,min=1,max=5"`
	ReviewText string `json:"review_text" validate:"max=2000"`
}

type DeleteProductReviewRequest struct {
	ID        int64 `json:"-" validate:"required"`
	ProductID int64 `json:"-" validate:"required"`
	UserID    int64 `json:"-" validate:"required"`
}

type ListProductReviewsRequest struct {
	ProductID int64  `json:"-"      validate:"required"`
	Cursor    string `json:"cursor"`
	Limit     int    `json:"limit"  validate:"min=0"`
	IsOwner   bool   `json:"-"`
}

type ListProductReviewsResponse struct {
	Items      []ProductReviewResponse `json:"items"`
	NextCursor string                  `json:"next_cursor"`
	HasMore    bool                    `json:"has_more"`
}

type ProductReviewSummaryResponse struct {
	ProductID     int64   `json:"product_id"`
	AverageRating float64 `json:"average_rating"`
	ReviewCount   int64   `json:"review_count"`
}

type GetProductReviewSummaryRequest struct {
	ProductID int64 `json:"-" validate:"required"`
	IsOwner   bool  `json:"-"`
}
