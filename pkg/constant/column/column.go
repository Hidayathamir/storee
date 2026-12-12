package column

type Column string

func (c Column) Str() string {
	return string(c)
}

func (c Column) Eq(value any) (string, any) {
	return string(c) + " = ?", value
}

func (c Column) In(value any) (string, any) {
	return string(c) + " IN ?", value
}

// The reason NotIn returns a "<column> NOT IN ?" predicate.
func (c Column) NotIn(value any) (string, any) {
	return string(c) + " NOT IN ?", value
}

// The reason Desc returns the column qualified for a descending ORDER BY.
func (c Column) Desc() string {
	return string(c) + " DESC"
}

// The reason InSubquery returns a "<column> IN (subquery)" predicate for the given subquery.
func (c Column) InSubquery(subquery any) (string, any) {
	return string(c) + " IN (?)", subquery
}

// The reason Gt returns a "<column> > ?" predicate.
func (c Column) Gt(value any) (string, any) {
	return string(c) + " > ?", value
}

func (c Column) Lt(value any) (string, any) {
	return string(c) + " < ?", value
}

// The reason IsNull returns a "<column> IS NULL" predicate.
func (c Column) IsNull() string {
	return string(c) + " IS NULL"
}

// The reason KeysetBefore returns the keyed-keyset predicate that positions a descending is because
// (created_at, id) ordered query strictly before the given cursor values.
func KeysetBefore(cursorCreatedAt any, cursorID any) (string, any, any) {
	return "(" + CreatedAt.Str() + ", " + ID.Str() + ") < (?, ?)", cursorCreatedAt, cursorID
}

func (c Column) Plus(value any) (string, any) {
	return string(c) + " + ?", value
}

const (
	ID                Column = "id"
	UserID            Column = "user_id"
	CreatedAt         Column = "created_at"
	UpdatedAt         Column = "updated_at"
	DeletedAt         Column = "deleted_at"
	Username          Column = "username"
	Topic             Column = "topic"
	Payload           Column = "payload"
	Status            Column = "status"
	VerificationToken Column = "verification_token"
	IsDefault         Column = "is_default"
	RecipientName     Column = "recipient_name"
	Phone             Column = "phone"
	Label             Column = "label"
	Province          Column = "province"
	City              Column = "city"
	District          Column = "district"
	PostalCode        Column = "postal_code"
	Detail            Column = "detail"
	Name              Column = "name"
	Slug              Column = "slug"
	ParentID          Column = "parent_id"
	CategoryID        Column = "category_id"
	Description       Column = "description"
	ImageURL          Column = "image_url"
	Position          Column = "position"
	ProductID         Column = "product_id"
	VariantID         Column = "variant_id"
	SKU               Column = "sku"
	Price             Column = "price"
	Stock             Column = "stock"
	OptionName        Column = "option_name"
	OptionValue       Column = "option_value"
	CartID            Column = "cart_id"
	Quantity          Column = "quantity"
	OrderID           Column = "order_id"
	OrderItemID       Column = "order_item_id"
	AddressID         Column = "address_id"
	Method            Column = "method"
	Amount            Column = "amount"
	Token             Column = "token"
	PaidAt            Column = "paid_at"
	Courier           Column = "courier"
	Service           Column = "service"
	TrackingNumber    Column = "tracking_number"
	ShippedAt         Column = "shipped_at"
	DeliveredAt       Column = "delivered_at"
	Rating            Column = "rating"
	ReviewText        Column = "review_text"
	AverageRating     Column = "average_rating"
	ReviewCount       Column = "review_count"
	Code              Column = "code"
	DiscountType      Column = "discount_type"
	DiscountValue     Column = "discount_value"
	MinSpend          Column = "min_spend"
	UsageLimit        Column = "usage_limit"
	UsedCount         Column = "used_count"
	ExpiresAt         Column = "expires_at"
	StartsAt          Column = "starts_at"
	EndsAt            Column = "ends_at"
	FlashSaleID       Column = "flash_sale_id"
	FlashPrice        Column = "flash_price"
	FlashStock        Column = "flash_stock"
	FlashUsed         Column = "flash_used"
	VoucherID         Column = "voucher_id"
	VoucherCode       Column = "voucher_code"
	DiscountAmount    Column = "discount_amount"
	Subtotal          Column = "subtotal"
	FlashSalePrice    Column = "flash_sale_price"
	RegularQuantity   Column = "regular_quantity"
	FlashQuantity     Column = "flash_quantity"
	UnitPrice         Column = "unit_price"
	FollowerID        Column = "follower_id"
	FollowingID       Column = "following_id"
	Type              Column = "type"
	ReadAt            Column = "read_at"
)
