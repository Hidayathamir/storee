package dto

import "time"

type FlashSaleVariantRequest struct {
	VariantID  int64 `json:"variant_id"  validate:"required"`
	FlashPrice int64 `json:"flash_price" validate:"min=0,max=9223372036854775807"`
	FlashStock int64 `json:"flash_stock" validate:"min=0,max=1000000000"`
}

type FlashSaleVariantResponse struct {
	ID          int64     `json:"id"`
	FlashSaleID int64     `json:"flash_sale_id"`
	VariantID   int64     `json:"variant_id"`
	FlashPrice  int64     `json:"flash_price"`
	FlashStock  int64     `json:"flash_stock"`
	FlashUsed   int64     `json:"flash_used"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type FlashSaleResponse struct {
	ID        int64                      `json:"id"`
	SellerID  *int64                     `json:"seller_id"`
	Name      string                     `json:"name"`
	StartsAt  time.Time                  `json:"starts_at"`
	EndsAt    time.Time                  `json:"ends_at"`
	Variants  []FlashSaleVariantResponse `json:"variants"`
	CreatedAt time.Time                  `json:"created_at"`
	UpdatedAt time.Time                  `json:"updated_at"`
}

type CreateFlashSaleRequest struct {
	Actor    Actor                     `json:"-"`
	Name     string                    `json:"name"      validate:"required,max=255"`
	StartsAt time.Time                 `json:"starts_at" validate:"required"`
	EndsAt   time.Time                 `json:"ends_at"   validate:"required"`
	Variants []FlashSaleVariantRequest `json:"variants"  validate:"required,min=1,max=100,dive"`
}

type UpdateFlashSaleRequest struct {
	Actor    Actor     `json:"-"`
	ID       int64     `json:"-"         validate:"required"`
	Name     string    `json:"name"      validate:"required,max=255"`
	StartsAt time.Time `json:"starts_at" validate:"required"`
	EndsAt   time.Time `json:"ends_at"   validate:"required"`
}

type DeleteFlashSaleRequest struct {
	Actor Actor `json:"-"`
	ID    int64 `json:"-" validate:"required"`
}

type GetFlashSaleRequest struct {
	ID int64 `json:"-" validate:"required"`
}

type ListFlashSalesRequest struct {
	SellerID *int64 `json:"seller_id"`
	Cursor   string `json:"cursor"`
	Limit    int    `json:"limit"     validate:"min=0"`
}

type ListFlashSalesResponse struct {
	Items      []FlashSaleResponse `json:"items"`
	NextCursor string              `json:"next_cursor"`
	HasMore    bool                `json:"has_more"`
}
