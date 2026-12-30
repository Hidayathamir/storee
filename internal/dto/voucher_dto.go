package dto

import "time"

type VoucherResponse struct {
	ID            int64     `json:"id"`
	SellerID      *int64    `json:"seller_id"`
	Code          string    `json:"code"`
	DiscountType  string    `json:"discount_type"`
	DiscountValue int64     `json:"discount_value"`
	MinSpend      int64     `json:"min_spend"`
	UsageLimit    int64     `json:"usage_limit"`
	PerUserLimit  int64     `json:"per_user_limit"`
	MaxDiscount   int64     `json:"max_discount"`
	UsedCount     int64     `json:"used_count"`
	StartsAt      time.Time `json:"starts_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateVoucherRequest struct {
	Actor         Actor      `json:"-"`
	Code          string     `json:"code"           validate:"required,max=100"`
	DiscountType  string     `json:"discount_type"  validate:"required,oneof=amount percent shipping"`
	DiscountValue int64      `json:"discount_value" validate:"required,min=1,max=9223372036854775807"`
	MinSpend      int64      `json:"min_spend"      validate:"min=0,max=9223372036854775807"`
	UsageLimit    int64      `json:"usage_limit"    validate:"min=0,max=9223372036854775807"`
	PerUserLimit  *int64     `json:"per_user_limit" validate:"omitempty,min=1,max=5"`
	MaxDiscount   int64      `json:"max_discount"   validate:"min=0,max=9223372036854775807"`
	StartsAt      *time.Time `json:"starts_at"`
	ExpiresAt     time.Time  `json:"expires_at"     validate:"required"`
}

type UpdateVoucherRequest struct {
	Actor         Actor      `json:"-"`
	ID            int64      `json:"-"              validate:"required"`
	Code          string     `json:"code"           validate:"required,max=100"`
	DiscountType  string     `json:"discount_type"  validate:"required,oneof=amount percent shipping"`
	DiscountValue int64      `json:"discount_value" validate:"required,min=1,max=9223372036854775807"`
	MinSpend      int64      `json:"min_spend"      validate:"min=0,max=9223372036854775807"`
	UsageLimit    int64      `json:"usage_limit"    validate:"min=0,max=9223372036854775807"`
	PerUserLimit  *int64     `json:"per_user_limit" validate:"omitempty,min=1,max=5"`
	MaxDiscount   int64      `json:"max_discount"   validate:"min=0,max=9223372036854775807"`
	StartsAt      *time.Time `json:"starts_at"`
	ExpiresAt     time.Time  `json:"expires_at"     validate:"required"`
}

type DeleteVoucherRequest struct {
	Actor Actor `json:"-"`
	ID    int64 `json:"-" validate:"required"`
}

type GetVoucherRequest struct {
	ID int64 `json:"-" validate:"required"`
}

type ListVouchersRequest struct {
	SellerID *int64 `json:"seller_id"`
	Cursor   string `json:"cursor"`
	Limit    int    `json:"limit"     validate:"min=0"`
}

// ListShopVouchersRequest asks for the vouchers that a shop shows to its visitors.
type ListShopVouchersRequest struct {
	SellerID int64 `json:"-" validate:"gt=0"`
}

type ListVouchersResponse struct {
	Items      []VoucherResponse `json:"items"`
	NextCursor string            `json:"next_cursor"`
	HasMore    bool              `json:"has_more"`
}
