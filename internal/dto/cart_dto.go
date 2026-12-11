package dto

import "time"

type CartItemResponse struct {
	ID          int64           `json:"id"`
	CartID      int64           `json:"cart_id"`
	VariantID   int64           `json:"variant_id"`
	Quantity    int64           `json:"quantity"`
	ProductID   int64           `json:"product_id"`
	ProductName string          `json:"product_name"`
	VariantSKU  string          `json:"variant_sku"`
	Price       int64           `json:"price"`
	Stock       int64           `json:"stock"`
	ImageURL    string          `json:"image_url"`
	Options     []VariantOption `json:"options"`
	Subtotal    int64           `json:"subtotal"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type CartResponse struct {
	ID        int64              `json:"id"`
	UserID    int64              `json:"user_id"`
	Items     []CartItemResponse `json:"items"`
	Total     int64              `json:"total"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

type AddCartItemRequest struct {
	UserID    int64 `json:"-"          validate:"required"`
	VariantID int64 `json:"variant_id" validate:"required"`
	Quantity  int64 `json:"quantity"   validate:"omitempty,min=1"`
}

type UpdateCartItemRequest struct {
	ID       int64 `json:"-"        validate:"required"`
	UserID   int64 `json:"-"        validate:"required"`
	Quantity int64 `json:"quantity" validate:"required,min=1"`
}

type DeleteCartItemRequest struct {
	ID     int64 `json:"-" validate:"required"`
	UserID int64 `json:"-" validate:"required"`
}

type GetCartRequest struct {
	UserID int64 `json:"-" validate:"required"`
}
