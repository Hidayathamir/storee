package dto

import "time"

type OrderItemResponse struct {
	ID          int64           `json:"id"`
	OrderID     int64           `json:"order_id"`
	VariantID   int64           `json:"variant_id"`
	ProductID   int64           `json:"product_id"`
	ProductName string          `json:"product_name"`
	VariantSKU  string          `json:"variant_sku"`
	UnitPrice   int64           `json:"unit_price"`
	Quantity    int64           `json:"quantity"`
	Subtotal    int64           `json:"subtotal"`
	Options     []VariantOption `json:"options"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type OrderResponse struct {
	ID        int64               `json:"id"`
	UserID    int64               `json:"user_id"`
	AddressID int64               `json:"address_id"`
	Status    string              `json:"status"`
	Total     int64               `json:"total"`
	Items     []OrderItemResponse `json:"items"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}

type CreateOrderRequest struct {
	UserID    int64 `json:"-"          validate:"required"`
	AddressID int64 `json:"address_id" validate:"required"`
}

type GetOrderRequest struct {
	ID     int64 `json:"-" validate:"required"`
	UserID int64 `json:"-" validate:"required"`
}

type ListOrdersRequest struct {
	UserID int64  `json:"-"      validate:"required"`
	Cursor string `json:"cursor"`
	Limit  int    `json:"limit"  validate:"min=0"`
}

type ListOrdersResponse struct {
	Items      []OrderResponse `json:"items"`
	NextCursor string          `json:"next_cursor"`
	HasMore    bool            `json:"has_more"`
}
