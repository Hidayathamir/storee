package dto

import "time"

type CreateBundleDealRequest struct {
	SellerID    int64     `json:"-"            validate:"required"`
	Name        string    `json:"name"         validate:"required,max=100"`
	MinQuantity int64     `json:"min_quantity" validate:"min=2,max=100"`
	Percent     int64     `json:"percent"      validate:"min=1,max=99"`
	StartsAt    time.Time `json:"starts_at"    validate:"required"`
	EndsAt      time.Time `json:"ends_at"      validate:"required,gtfield=StartsAt"`
	ProductIDs  []int64   `json:"product_ids"  validate:"min=1,max=50,unique,dive,gt=0"`
}

type UpdateBundleDealRequest struct {
	ID int64 `json:"-" validate:"gt=0"`
	CreateBundleDealRequest
}

type DeleteBundleDealRequest struct {
	SellerID int64 `json:"-" validate:"required"`
	ID       int64 `json:"-" validate:"gt=0"`
}

type ListBundleDealsRequest struct {
	SellerID int64 `json:"-" validate:"required"`
}

type ListProductBundleDealsRequest struct {
	ProductID int64 `json:"-" validate:"gt=0"`
}

type ListBundleDealsResponse struct {
	Items []BundleDealResponse `json:"items"`
}

// BundleDealResponse has the products that a visitor can buy. The seller sees all of them.
type BundleDealResponse struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	MinQuantity int64             `json:"min_quantity"`
	Percent     int64             `json:"percent"`
	StartsAt    time.Time         `json:"starts_at"`
	EndsAt      time.Time         `json:"ends_at"`
	Products    []ProductResponse `json:"products"`
}
