package dto

import "time"

type WishlistItemResponse struct {
	ID        int64            `json:"id"`
	UserID    int64            `json:"user_id"`
	ProductID int64            `json:"product_id"`
	Product   *ProductResponse `json:"product"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

type AddWishlistItemRequest struct {
	Actor     Actor `json:"-"`
	UserID    int64 `json:"-" validate:"required"`
	ProductID int64 `json:"-" validate:"required"`
}

type RemoveWishlistItemRequest struct {
	UserID    int64 `json:"-" validate:"required"`
	ProductID int64 `json:"-" validate:"required"`
}

type ListWishlistRequest struct {
	Actor  Actor  `json:"-"`
	UserID int64  `json:"-"      validate:"required"`
	Cursor string `json:"cursor"`
	Limit  int    `json:"limit"  validate:"min=0"`
}

type ListWishlistResponse struct {
	Items      []WishlistItemResponse `json:"items"`
	NextCursor string                 `json:"next_cursor"`
	HasMore    bool                   `json:"has_more"`
}

type WishlistStatusResponse struct {
	Wishlisted bool  `json:"wishlisted"`
	ProductID  int64 `json:"product_id"`
}

type GetWishlistStatusRequest struct {
	Actor     Actor `json:"-"`
	UserID    int64 `json:"-" validate:"required"`
	ProductID int64 `json:"-" validate:"required"`
}
