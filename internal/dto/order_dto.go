package dto

import "time"

type OrderItemResponse struct {
	ID              int64           `json:"id"`
	SellerID        *int64          `json:"seller_id"`
	OrderID         int64           `json:"order_id"`
	VariantID       int64           `json:"variant_id"`
	ProductID       int64           `json:"product_id"`
	ProductName     string          `json:"product_name"`
	ImageURL        string          `json:"image_url"`
	VariantSKU      string          `json:"variant_sku"`
	UnitPrice       int64           `json:"unit_price"`
	Quantity        int64           `json:"quantity"`
	FlashSalePrice  *int64          `json:"flash_sale_price"`
	RegularQuantity int64           `json:"regular_quantity"`
	FlashQuantity   int64           `json:"flash_quantity"`
	Subtotal        int64           `json:"subtotal"`
	Options         []VariantOption `json:"options"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type OrderResponse struct {
	ID             int64               `json:"id"`
	UserID         int64               `json:"user_id"`
	AddressID      int64               `json:"address_id"`
	Status         string              `json:"status"`
	Total          int64               `json:"total"`
	Subtotal       int64               `json:"subtotal"`
	VoucherID      *int64              `json:"voucher_id"`
	VoucherCode    string              `json:"voucher_code"`
	DiscountAmount int64               `json:"discount_amount"`
	ExpiresAt      time.Time           `json:"expires_at"`
	Items          []OrderItemResponse `json:"items"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

type CreateOrderRequest struct {
	UserID      int64  `json:"-"            validate:"required"`
	AddressID   int64  `json:"address_id"   validate:"required"`
	VoucherCode string `json:"voucher_code" validate:"omitempty,max=100"`
}

type GetOrderRequest struct {
	ID     int64 `json:"-" validate:"required"`
	UserID int64 `json:"-" validate:"required"`
}

type CancelOrderRequest struct {
	ID     int64 `json:"-" validate:"required"`
	UserID int64 `json:"-" validate:"required"`
}

const (
	ListOrdersScopeBuyer  = "buyer"
	ListOrdersScopeSeller = "seller"
)

// ListOrdersRequest selects buyer or seller scope. SellerID is set only in
// seller scope and always equals the authenticated caller (enforced in the
// controller). Status is an exact order status filter when non-empty.
type ListOrdersRequest struct {
	UserID   int64  `json:"-"         validate:"required"`
	SellerID *int64 `json:"seller_id"`
	Scope    string `json:"-"         validate:"required,oneof=buyer seller"`
	Status   string `json:"status"    validate:"omitempty,oneof=pending_payment paid cancelled shipped completed"`
	Cursor   string `json:"cursor"`
	Limit    int    `json:"limit"     validate:"min=0"`
}

type ListOrdersResponse struct {
	Items      []OrderResponse `json:"items"`
	NextCursor string          `json:"next_cursor"`
	HasMore    bool            `json:"has_more"`
}
