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

// NotIn returns a "<column> NOT IN ?" predicate.
func (c Column) NotIn(value any) (string, any) {
	return string(c) + " NOT IN ?", value
}

// Desc returns the column qualified for a descending ORDER BY.
func (c Column) Desc() string {
	return string(c) + " DESC"
}

// InSubquery returns a "<column> IN (subquery)" predicate for the given subquery.
func (c Column) InSubquery(subquery any) (string, any) {
	return string(c) + " IN (?)", subquery
}

// Gt returns a "<column> > ?" predicate.
func (c Column) Gt(value any) (string, any) {
	return string(c) + " > ?", value
}

func (c Column) Lt(value any) (string, any) {
	return string(c) + " < ?", value
}

// Lte returns a "<column> <= ?" predicate.
func (c Column) Lte(value any) (string, any) {
	return string(c) + " <= ?", value
}

// IsNull returns a "<column> IS NULL" predicate.
func (c Column) IsNull() string {
	return string(c) + " IS NULL"
}

// KeysetBefore returns the keyed-keyset predicate that positions a descending
// (created_at, id) ordered query strictly before the given cursor values.
func KeysetBefore(cursorCreatedAt any, cursorID any) (string, any, any) {
	return "(" + CreatedAt.Str() + ", " + ID.Str() + ") < (?, ?)", cursorCreatedAt, cursorID
}

func (c Column) Plus(value any) (string, any) {
	return string(c) + " + ?", value
}

const (
	ID                         Column = "id"
	UserID                     Column = "user_id"
	CreatedAt                  Column = "created_at"
	UpdatedAt                  Column = "updated_at"
	DeletedAt                  Column = "deleted_at"
	Username                   Column = "username"
	Topic                      Column = "topic"
	Payload                    Column = "payload"
	Status                     Column = "status"
	VerificationToken          Column = "verification_token"
	IsDefault                  Column = "is_default"
	RecipientName              Column = "recipient_name"
	Phone                      Column = "phone"
	Label                      Column = "label"
	Province                   Column = "province"
	City                       Column = "city"
	District                   Column = "district"
	PostalCode                 Column = "postal_code"
	Detail                     Column = "detail"
	Name                       Column = "name"
	Slug                       Column = "slug"
	SoldCount                  Column = "sold_count"
	RemovedReason              Column = "removed_reason"
	RemovedDraft               Column = "removed_draft"
	ParentID                   Column = "parent_id"
	CategoryID                 Column = "category_id"
	SellerID                   Column = "seller_id"
	RequestID                  Column = "request_id"
	SellerAmount               Column = "seller_amount"
	SellerNote                 Column = "seller_note"
	AdminNote                  Column = "admin_note"
	Decision                   Column = "decision"
	IsAdmin                    Column = "is_admin"
	PerUserLimit               Column = "per_user_limit"
	Description                Column = "description"
	ImageURL                   Column = "image_url"
	Position                   Column = "position"
	ProductID                  Column = "product_id"
	VariantID                  Column = "variant_id"
	SKU                        Column = "sku"
	Price                      Column = "price"
	Stock                      Column = "stock"
	OptionName                 Column = "option_name"
	OptionValue                Column = "option_value"
	CartID                     Column = "cart_id"
	Quantity                   Column = "quantity"
	OrderID                    Column = "order_id"
	CheckoutID                 Column = "checkout_id"
	OrderItemID                Column = "order_item_id"
	AddressID                  Column = "address_id"
	Method                     Column = "method"
	Amount                     Column = "amount"
	Token                      Column = "token"
	PaidAt                     Column = "paid_at"
	Courier                    Column = "courier"
	Service                    Column = "service"
	TrackingNumber             Column = "tracking_number"
	ShippedAt                  Column = "shipped_at"
	DeliveredAt                Column = "delivered_at"
	NextStepAt                 Column = "next_step_at"
	ShipmentID                 Column = "shipment_id"
	Rating                     Column = "rating"
	ReviewText                 Column = "review_text"
	ReviewID                   Column = "review_id"
	SellerReply                Column = "seller_reply"
	SellerRepliedAt            Column = "seller_replied_at"
	AverageRating              Column = "average_rating"
	ReviewCount                Column = "review_count"
	PhotoReviewCount           Column = "photo_review_count"
	Code                       Column = "code"
	DiscountType               Column = "discount_type"
	DiscountValue              Column = "discount_value"
	MinSpend                   Column = "min_spend"
	UsageLimit                 Column = "usage_limit"
	UsedCount                  Column = "used_count"
	ExpiresAt                  Column = "expires_at"
	StartsAt                   Column = "starts_at"
	EndsAt                     Column = "ends_at"
	DealID                     Column = "deal_id"
	FlashSaleID                Column = "flash_sale_id"
	FlashPrice                 Column = "flash_price"
	FlashStock                 Column = "flash_stock"
	FlashUsed                  Column = "flash_used"
	VoucherID                  Column = "voucher_id"
	ShippingVoucherID          Column = "shipping_voucher_id"
	VoucherCode                Column = "voucher_code"
	DiscountAmount             Column = "discount_amount"
	Subtotal                   Column = "subtotal"
	FlashSalePrice             Column = "flash_sale_price"
	RegularQuantity            Column = "regular_quantity"
	FlashQuantity              Column = "flash_quantity"
	FlashSaleVariantID         Column = "flash_sale_variant_id"
	UnitPrice                  Column = "unit_price"
	FollowerID                 Column = "follower_id"
	FollowingID                Column = "following_id"
	Type                       Column = "type"
	ReadAt                     Column = "read_at"
	BannedAt                   Column = "banned_at"
	BanReason                  Column = "ban_reason"
	BannedBy                   Column = "banned_by"
	BlockerID                  Column = "blocker_id"
	BlockedID                  Column = "blocked_id"
	ReporterID                 Column = "reporter_id"
	ReportedID                 Column = "reported_id"
	ResolvedAt                 Column = "resolved_at"
	ResolvedBy                 Column = "resolved_by"
	SenderID                   Column = "sender_id"
	RecipientID                Column = "recipient_id"
	ClientMessageID            Column = "client_message_id"
	IdempotencyKey             Column = "idempotency_key"
	ConsumerGroup              Column = "consumer_group"
	Key                        Column = "key"
	AttemptCount               Column = "attempt_count"
	NextAttemptAt              Column = "next_attempt_at"
	LastError                  Column = "last_error"
	TokenVersion               Column = "token_version"
	Password                   Column = "password"
	AvatarURL                  Column = "avatar_url"
	Bio                        Column = "bio"
	EmailVerifiedAt            Column = "email_verified_at"
	VerificationTokenExpiresAt Column = "verification_token_expires_at"
	VerificationSentAt         Column = "verification_sent_at"
	PasswordResetSentAt        Column = "password_reset_sent_at"
	Email                      Column = "email"
)
