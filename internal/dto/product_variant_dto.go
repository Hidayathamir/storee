package dto

import "time"

type VariantOption struct {
	Name  string `json:"name"  validate:"required,max=100"`
	Value string `json:"value" validate:"required,max=100"`
}

type ProductVariantResponse struct {
	ID             int64           `json:"id"`
	ProductID      int64           `json:"product_id"`
	SKU            string          `json:"sku"`
	Price          int64           `json:"price"`
	FlashSalePrice *int64          `json:"flash_sale_price"`
	FlashAvailable int64           `json:"flash_available"`
	FlashEndsAt    *time.Time      `json:"flash_ends_at"`
	Stock          int64           `json:"stock"`
	Options        []VariantOption `json:"options"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type CreateProductVariantRequest struct {
	Actor     Actor           `json:"-"`
	ProductID int64           `json:"-"       validate:"required"`
	SKU       string          `json:"sku"     validate:"required,max=100"`
	Price     int64           `json:"price"   validate:"min=0,max=9223372036854775807"`
	Stock     int64           `json:"stock"   validate:"min=0,max=1000000000"`
	Options   []VariantOption `json:"options" validate:"max=10,dive"`
}

// UpdateProductVariantRequest replaces a variant. Stock is left unchanged when
// it is absent. ExpectedStock is the value the seller last saw; the update is
// refused when sales have changed it since.
type UpdateProductVariantRequest struct {
	Actor         Actor           `json:"-"`
	ID            int64           `json:"-"              validate:"required"`
	SKU           string          `json:"sku"            validate:"required,max=100"`
	Price         int64           `json:"price"          validate:"min=0,max=9223372036854775807"`
	Stock         *int64          `json:"stock"          validate:"omitempty,min=0,max=1000000000"`
	ExpectedStock *int64          `json:"expected_stock" validate:"required_with=Stock,omitempty,min=0"`
	Options       []VariantOption `json:"options"        validate:"max=10,dive"`
}

type ListProductVariantsRequest struct {
	Actor     Actor `json:"-"`
	ProductID int64 `json:"-" validate:"required"`
}

type ListProductVariantsResponse struct {
	Items []ProductVariantResponse `json:"items"`
}

type DeleteProductVariantRequest struct {
	Actor Actor `json:"-"`
	ID    int64 `json:"id" validate:"required"`
}

type DecrementVariantStockRequest struct {
	VariantID int64 `json:"-" validate:"required"`
	Quantity  int64 `json:"-" validate:"required,min=1"`
}
