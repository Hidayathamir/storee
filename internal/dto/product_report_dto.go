package dto

import "time"

// CreateProductReportRequest reports a product to the admins.
type CreateProductReportRequest struct {
	UserID    int64  `json:"-"      validate:"required"`
	ProductID int64  `json:"-"      validate:"required,min=1"`
	Reason    string `json:"reason" validate:"required,oneof=prohibited counterfeit misleading offensive other"`
	Note      string `json:"note"   validate:"max=1000"`
}

// ListProductReportsRequest lists open or resolved reports, newest first. BeforeID is the
// id of the last report of the previous page.
type ListProductReportsRequest struct {
	Resolved bool  `json:"resolved"`
	BeforeID int64 `json:"before_id" validate:"min=0"`
	Limit    int   `json:"limit"     validate:"min=0,max=50"`
}

// ResolveProductReportRequest closes a report and keeps the product.
type ResolveProductReportRequest struct {
	AdminID int64 `json:"-" validate:"required"`
	ID      int64 `json:"-" validate:"required,min=1"`
}

// RemoveProductRequest takes a product down. The seller sees the reason.
type RemoveProductRequest struct {
	AdminID   int64  `json:"-"      validate:"required"`
	ProductID int64  `json:"-"      validate:"required,min=1"`
	Reason    string `json:"reason" validate:"required,max=500"`
}

// RestoreProductRequest puts a removed product back for sale.
type RestoreProductRequest struct {
	ProductID int64 `json:"-" validate:"required,min=1"`
}

// ProductReportResponse has the product as it is now. ProductStatus is "deleted" when the
// seller deleted it.
type ProductReportResponse struct {
	ID              int64          `json:"id"`
	ProductID       int64          `json:"product_id"`
	ProductName     string         `json:"product_name"`
	ProductImageURL string         `json:"product_image_url"`
	ProductStatus   string         `json:"product_status"`
	Seller          *SellerProfile `json:"seller"`
	Reporter        SellerProfile  `json:"reporter"`
	Reason          string         `json:"reason"`
	Note            string         `json:"note"`
	ResolvedAt      *time.Time     `json:"resolved_at"`
	CreatedAt       time.Time      `json:"created_at"`
}

type ListProductReportsResponse struct {
	Items   []ProductReportResponse `json:"items"`
	HasMore bool                    `json:"has_more"`
}
