package dto

import "time"

// CartItemResponse is one cart line. Unavailable means the variant was deleted;
// the line blocks checkout until the buyer removes it.
type CartItemResponse struct {
	ID             int64           `json:"id"`
	CartID         int64           `json:"cart_id"`
	VariantID      int64           `json:"variant_id"`
	Quantity       int64           `json:"quantity"`
	ProductID      int64           `json:"product_id"`
	ProductName    string          `json:"product_name"`
	SellerID       int64           `json:"seller_id"`
	SellerName     string          `json:"seller_name"`
	VariantSKU     string          `json:"variant_sku"`
	Price          int64           `json:"price"`
	FlashSalePrice *int64          `json:"flash_sale_price"`
	FlashAvailable int64           `json:"flash_available"`
	Stock          int64           `json:"stock"`
	ImageURL       string          `json:"image_url"`
	Options        []VariantOption `json:"options"`
	Unavailable    bool            `json:"unavailable"`
	Subtotal       int64           `json:"subtotal"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// CartPreviewRequest prices the cart. Without ItemIDs it prices all items.
type CartPreviewRequest struct {
	UserID              int64            `json:"-"                     validate:"required"`
	VoucherCode         string           `json:"voucher_code"          validate:"omitempty,max=100"`
	ShippingVoucherCode string           `json:"shipping_voucher_code" validate:"omitempty,max=100"`
	AddressID           int64            `json:"address_id"`
	Shipping            []ShippingChoice `json:"shipping"              validate:"omitempty,dive"`
	ItemIDs             []int64          `json:"item_ids"              validate:"omitempty,max=200,unique"`
}

// ShippingChoice is the courier service for the parcel of one shop. SellerID 0 is
// the platform.
type ShippingChoice struct {
	SellerID int64  `json:"seller_id"`
	Code     string `json:"code"      validate:"required,max=50"`
}

type ShippingOption struct {
	Code    string `json:"code"`
	Courier string `json:"courier"`
	Service string `json:"service"`
	Cost    int64  `json:"cost"`
}

// ShippingQuote is the parcel of one shop. Code is the chosen or the default option.
type ShippingQuote struct {
	SellerID    int64            `json:"seller_id"`
	SellerName  string           `json:"seller_name"`
	WeightGrams int64            `json:"weight_grams"`
	Code        string           `json:"code"`
	Cost        int64            `json:"cost"`
	Options     []ShippingOption `json:"options"`
}

// CartPreviewResponse is what a checkout would cost. Without an address there are no
// shipping quotes, and the total has no shipping cost.
type CartPreviewResponse struct {
	Subtotal         int64           `json:"subtotal"`
	BundleDiscount   int64           `json:"bundle_discount"`
	DiscountAmount   int64           `json:"discount_amount"`
	ShippingCost     int64           `json:"shipping_cost"`
	ShippingDiscount int64           `json:"shipping_discount"`
	Shipping         []ShippingQuote `json:"shipping"`
	Total            int64           `json:"total"`
}

type CartResponse struct {
	ID             int64              `json:"id"`
	UserID         int64              `json:"user_id"`
	Items          []CartItemResponse `json:"items"`
	BundleDiscount int64              `json:"bundle_discount"`
	Total          int64              `json:"total"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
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

type ListCartVouchersRequest struct {
	UserID  int64   `json:"-" validate:"required"`
	ItemIDs []int64 `json:"-" validate:"omitempty,max=200,unique"`
}

// CartVoucher is a voucher for a cart. Saving is the money it takes off now; with a
// Reason the cart cannot use it yet.
type CartVoucher struct {
	VoucherResponse
	Saving int64  `json:"saving"`
	Reason string `json:"reason"`
}

type ListCartVouchersResponse struct {
	Items []CartVoucher `json:"items"`
}
