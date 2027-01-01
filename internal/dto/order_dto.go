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

// OrderCheckout tells the buyer which orders one payment covers.
type OrderCheckout struct {
	ID       int64   `json:"id"`
	Total    int64   `json:"total"`
	OrderIDs []int64 `json:"order_ids"`
}

// DeliveryAddress is the address at the time of the order.
type DeliveryAddress struct {
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	Province      string `json:"province"`
	City          string `json:"city"`
	District      string `json:"district"`
	PostalCode    string `json:"postal_code"`
	Detail        string `json:"detail"`
}

// RefundResponse is the money that the buyer got back.
type RefundResponse struct {
	Amount    int64     `json:"amount"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// ReturnResponse is the buyer's request to return an order. Decision is empty
// while the request is open.
type ReturnResponse struct {
	OrderID    int64     `json:"order_id"`
	Reason     string    `json:"reason"`
	Detail     string    `json:"detail"`
	SellerNote string    `json:"seller_note"`
	AdminNote  string    `json:"admin_note"`
	Decision   string    `json:"decision"`
	PhotoIDs   []int64   `json:"photo_ids"`
	CreatedAt  time.Time `json:"created_at"`
}

// GetSellerDashboardRequest asks for the last Days days, today included.
type GetSellerDashboardRequest struct {
	SellerID int64 `json:"-"    validate:"required"`
	Days     int   `json:"days" validate:"oneof=7 30 90"`
}

// SellerSales counts the paid orders that were not cancelled or refunded. Sales is
// what the shop gets: without shipping, and minus its own vouchers.
type SellerSales struct {
	Orders int64 `json:"orders"`
	Units  int64 `json:"units"`
	Sales  int64 `json:"sales"`
}

// SellerDaySales has the sales of one day in the shop time zone (UTC+7).
type SellerDaySales struct {
	Date string `json:"date"`
	SellerSales
}

// SellerBestProduct has the sales of one product at item prices, before vouchers.
type SellerBestProduct struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	ImageURL    string `json:"image_url"`
	Units       int64  `json:"units"`
	Sales       int64  `json:"sales"`
}

// SellerToDo counts what waits for the seller now.
type SellerToDo struct {
	ToShip            int64 `json:"to_ship"`
	Returns           int64 `json:"returns"`
	UnansweredReviews int64 `json:"unanswered_reviews"`
	SoldOut           int64 `json:"sold_out"`
}

// SellerDashboardResponse compares Current with Previous, the same number of days
// before it. Daily has every day of the current period, oldest first.
type SellerDashboardResponse struct {
	Days         int                 `json:"days"`
	ToDo         SellerToDo          `json:"to_do"`
	Current      SellerSales         `json:"current"`
	Previous     SellerSales         `json:"previous"`
	Daily        []SellerDaySales    `json:"daily"`
	BestProducts []SellerBestProduct `json:"best_products"`
}

// OrderResponse is the order of one shop. Checkout is null for sellers, and a
// seller gets DeliveryAddress only after payment. ExpiresAt is the deadline of the
// current status.
type OrderResponse struct {
	ID                  int64               `json:"id"`
	SellerID            *int64              `json:"seller_id"`
	Seller              *SellerProfile      `json:"seller"`
	Checkout            *OrderCheckout      `json:"checkout"`
	DeliveryAddress     *DeliveryAddress    `json:"delivery_address"`
	UserID              int64               `json:"user_id"`
	AddressID           int64               `json:"address_id"`
	Status              string              `json:"status"`
	Total               int64               `json:"total"`
	Subtotal            int64               `json:"subtotal"`
	SellerAmount        int64               `json:"seller_amount"`
	ShippingCost        int64               `json:"shipping_cost"`
	ShippingCourier     string              `json:"shipping_courier"`
	ShippingService     string              `json:"shipping_service"`
	Refund              *RefundResponse     `json:"refund"`
	Return              *ReturnResponse     `json:"return_request"`
	BundleDiscount      int64               `json:"bundle_discount"`
	VoucherID           *int64              `json:"voucher_id"`
	VoucherCode         string              `json:"voucher_code"`
	DiscountAmount      int64               `json:"discount_amount"`
	ShippingVoucherCode string              `json:"shipping_voucher_code"`
	ShippingDiscount    int64               `json:"shipping_discount"`
	ExpiresAt           time.Time           `json:"expires_at"`
	Items               []OrderItemResponse `json:"items"`
	CreatedAt           time.Time           `json:"created_at"`
	UpdatedAt           time.Time           `json:"updated_at"`
}

// CheckoutResponse is the result of a checkout: one payment and one order per shop.
type CheckoutResponse struct {
	ID                  int64           `json:"id"`
	Subtotal            int64           `json:"subtotal"`
	BundleDiscount      int64           `json:"bundle_discount"`
	DiscountAmount      int64           `json:"discount_amount"`
	ShippingDiscount    int64           `json:"shipping_discount"`
	ShippingCost        int64           `json:"shipping_cost"`
	Total               int64           `json:"total"`
	VoucherCode         string          `json:"voucher_code"`
	ShippingVoucherCode string          `json:"shipping_voucher_code"`
	ExpiresAt           time.Time       `json:"expires_at"`
	Orders              []OrderResponse `json:"orders"`
}

// CreateOrderRequest checks out the cart. A shop without a choice in Shipping gets the
// default courier.
// CreateOrderRequest buys cart items. Without ItemIDs it buys all items; the others stay in the cart.
type CreateOrderRequest struct {
	UserID              int64            `json:"-"                     validate:"required"`
	AddressID           int64            `json:"address_id"            validate:"required"`
	VoucherCode         string           `json:"voucher_code"          validate:"omitempty,max=100"`
	ShippingVoucherCode string           `json:"shipping_voucher_code" validate:"omitempty,max=100"`
	Shipping            []ShippingChoice `json:"shipping"              validate:"omitempty,dive"`
	ItemIDs             []int64          `json:"item_ids"              validate:"omitempty,max=200,unique"`
	ExpectedTotal       *int64           `json:"expected_total"        validate:"omitempty,min=0"`
}

type GetOrderRequest struct {
	Actor  Actor `json:"-"`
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
	ListOrdersScopeAll    = "all"
)

// ListOrdersRequest selects buyer or seller scope. SellerID is set only in
// seller scope and always equals the authenticated caller (enforced in the
// controller). Scope all is for admins. Status is an exact order status filter when non-empty.
type ListOrdersRequest struct {
	Actor    Actor  `json:"-"`
	UserID   int64  `json:"-"         validate:"required"`
	SellerID *int64 `json:"seller_id"`
	Scope    string `json:"-"         validate:"required,oneof=buyer seller all"`
	Status   string `json:"status"    validate:"omitempty,oneof=pending_payment paid cancelled shipped completed return_requested return_disputed refunded"`
	Cursor   string `json:"cursor"`
	Limit    int    `json:"limit"     validate:"min=0"`
}

type ListOrdersResponse struct {
	Items      []OrderResponse `json:"items"`
	NextCursor string          `json:"next_cursor"`
	HasMore    bool            `json:"has_more"`
}
