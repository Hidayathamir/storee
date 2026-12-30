package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
)

// Checkout is one payment. It holds one order per shop.
type Checkout struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	UserID    int64     `gorm:"column:user_id"`
	Total     int64     `gorm:"column:total"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
	Orders    []Order   `gorm:"foreignKey:CheckoutID;references:ID"`
}

func (c *Checkout) TableName() string {
	return table.Checkout
}

// DeliveryAddress is the copy of an address that an order keeps. It is stored as
// JSON, so the tags are column data.
type DeliveryAddress struct {
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	Province      string `json:"province"`
	City          string `json:"city"`
	District      string `json:"district"`
	PostalCode    string `json:"postal_code"`
	Detail        string `json:"detail"`
}

// Order holds the items of one shop. SellerID is nil when the items have no
// seller, or when an order from before the split has items of several shops.
// ExpiresAt is the deadline of the current status: to pay, to ship, to complete by
// itself, or to answer a return request. SellerAmount is what the seller gets when
// the order completes. Total contains ShippingCost
// minus ShippingDiscount, SellerAmount does not.
type Order struct {
	ID                  int64            `gorm:"column:id;primaryKey"`
	CheckoutID          int64            `gorm:"column:checkout_id"`
	SellerID            *int64           `gorm:"column:seller_id"`
	UserID              int64            `gorm:"column:user_id"`
	AddressID           int64            `gorm:"column:address_id"`
	Status              string           `gorm:"column:status"`
	Total               int64            `gorm:"column:total"`
	Subtotal            int64            `gorm:"column:subtotal"`
	SellerAmount        int64            `gorm:"column:seller_amount"`
	ShippingCost        int64            `gorm:"column:shipping_cost"`
	ShippingCourier     string           `gorm:"column:shipping_courier"`
	ShippingService     string           `gorm:"column:shipping_service"`
	VoucherID           *int64           `gorm:"column:voucher_id"`
	ExpiresAt           time.Time        `gorm:"column:expires_at"`
	VoucherCode         string           `gorm:"column:voucher_code"`
	DiscountAmount      int64            `gorm:"column:discount_amount"`
	BundleDiscount      int64            `gorm:"column:bundle_discount"`
	ShippingVoucherID   *int64           `gorm:"column:shipping_voucher_id"`
	ShippingVoucherCode string           `gorm:"column:shipping_voucher_code"`
	ShippingDiscount    int64            `gorm:"column:shipping_discount"`
	CreatedAt           time.Time        `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt           time.Time        `gorm:"column:updated_at;autoUpdateTime"`
	Address             *Address         `gorm:"foreignKey:AddressID;references:ID"`
	DeliveryAddress     *DeliveryAddress `gorm:"column:delivery_address;serializer:json"`
	Seller              *User            `gorm:"foreignKey:SellerID;references:ID"`
	Refund              *Refund          `gorm:"foreignKey:OrderID;references:ID"`
	Return              *OrderReturn     `gorm:"foreignKey:OrderID;references:ID"`
	Checkout            *Checkout        `gorm:"foreignKey:CheckoutID;references:ID"`
	Items               []OrderItem      `gorm:"foreignKey:OrderID;references:ID"`
}

// GoodsTotal returns the price of the goods after the bundle deals, which the seller pays.
// Vouchers discount this amount.
func (o *Order) GoodsTotal() int64 {
	return o.Subtotal - o.BundleDiscount
}

// SellerIDs returns the seller of every item.
func (o *Order) SellerIDs() []*int64 {
	ids := make([]*int64, 0, len(o.Items))
	for _, item := range o.Items {
		ids = append(ids, item.SellerID)
	}
	return ids
}

func (o *Order) TableName() string {
	return table.Order
}

type OrderList []Order

const (
	OrderStatusPendingPayment = "pending_payment"
	OrderStatusPaid           = "paid"
	OrderStatusCancelled      = "cancelled"
	OrderStatusShipped        = "shipped"
	OrderStatusCompleted      = "completed"

	OrderStatusReturnRequested = "return_requested"
	OrderStatusReturnDisputed  = "return_disputed"
	OrderStatusRefunded        = "refunded"
)

// Refund gives the total of one order back to the buyer.
type Refund struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	OrderID   int64     `gorm:"column:order_id"`
	UserID    int64     `gorm:"column:user_id"`
	Amount    int64     `gorm:"column:amount"`
	Reason    string    `gorm:"column:reason"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (r *Refund) TableName() string {
	return table.Refund
}

const (
	RefundReasonLatePayment    = "late_payment"
	RefundReasonNotShipped     = "not_shipped"
	RefundReasonReturned       = "returned"
	RefundReasonShopClosed     = "shop_closed"
	RefundReasonBuyerCancelled = "buyer_cancelled"
)

// OrderReturn is the buyer's request to get the money of a shipped order back.
// Decision is empty while the request is open.
type OrderReturn struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	OrderID    int64     `gorm:"column:order_id"`
	Reason     string    `gorm:"column:reason"`
	Detail     string    `gorm:"column:detail"`
	SellerNote string    `gorm:"column:seller_note"`
	AdminNote  string    `gorm:"column:admin_note"`
	Decision   string    `gorm:"column:decision"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime"`

	Photos []OrderReturnPhoto `gorm:"foreignKey:OrderID;references:OrderID"`
}

func (r *OrderReturn) TableName() string {
	return table.OrderReturn
}

// OrderReturnPhoto is a private photo that the buyer adds to a return request.
type OrderReturnPhoto struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	OrderID   int64     `gorm:"column:order_id"`
	PhotoKey  string    `gorm:"column:photo_key"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (p *OrderReturnPhoto) TableName() string {
	return table.OrderReturnPhoto
}

const (
	ReturnDecisionApproved  = "approved"
	ReturnDecisionRejected  = "rejected"
	ReturnDecisionWithdrawn = "withdrawn"
)

type OrderItem struct {
	ID                 int64             `gorm:"column:id;primaryKey"`
	SellerID           *int64            `gorm:"column:seller_id"`
	OrderID            int64             `gorm:"column:order_id"`
	VariantID          int64             `gorm:"column:variant_id"`
	ProductID          int64             `gorm:"column:product_id"`
	ProductName        string            `gorm:"column:product_name"`
	ImageURL           string            `gorm:"column:image_url"`
	VariantSKU         string            `gorm:"column:variant_sku"`
	UnitPrice          int64             `gorm:"column:unit_price"`
	Quantity           int64             `gorm:"column:quantity"`
	FlashSalePrice     *int64            `gorm:"column:flash_sale_price"`
	RegularQuantity    int64             `gorm:"column:regular_quantity"`
	FlashQuantity      int64             `gorm:"column:flash_quantity"`
	FlashSaleVariantID *int64            `gorm:"column:flash_sale_variant_id"`
	CreatedAt          time.Time         `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          time.Time         `gorm:"column:updated_at;autoUpdateTime"`
	Options            []OrderItemOption `gorm:"foreignKey:OrderItemID;references:ID"`
}

func (oi *OrderItem) TableName() string {
	return table.OrderItem
}

type OrderItemList []OrderItem

type OrderItemOption struct {
	ID          int64     `gorm:"column:id;primaryKey"`
	OrderItemID int64     `gorm:"column:order_item_id"`
	OptionName  string    `gorm:"column:option_name"`
	OptionValue string    `gorm:"column:option_value"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (oio *OrderItemOption) TableName() string {
	return table.OrderItemOption
}

type OrderItemOptionList []OrderItemOption
