package dto

import "time"

type AddressResponse struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	RecipientName string    `json:"recipient_name"`
	Phone         string    `json:"phone"`
	Label         string    `json:"label"`
	Province      string    `json:"province"`
	City          string    `json:"city"`
	District      string    `json:"district"`
	PostalCode    string    `json:"postal_code"`
	Detail        string    `json:"detail"`
	IsDefault     bool      `json:"is_default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateAddressRequest struct {
	UserID        int64  `json:"-"              validate:"required"`
	RecipientName string `json:"recipient_name" validate:"required,max=100"`
	Phone         string `json:"phone"          validate:"required,numeric,min=9,max=16"`
	Label         string `json:"label"          validate:"omitempty,oneof=home office other"`
	Province      string `json:"province"       validate:"required,max=100"`
	City          string `json:"city"           validate:"required,max=100"`
	District      string `json:"district"       validate:"required,max=100"`
	PostalCode    string `json:"postal_code"    validate:"required,max=20"`
	Detail        string `json:"detail"         validate:"required,max=255"`
	IsDefault     bool   `json:"is_default"`
}

type UpdateAddressRequest struct {
	ID            int64  `json:"-"              validate:"required"`
	UserID        int64  `json:"-"              validate:"required"`
	RecipientName string `json:"recipient_name" validate:"required,max=100"`
	Phone         string `json:"phone"          validate:"required,numeric,min=9,max=16"`
	Label         string `json:"label"          validate:"omitempty,oneof=home office other"`
	Province      string `json:"province"       validate:"required,max=100"`
	City          string `json:"city"           validate:"required,max=100"`
	District      string `json:"district"       validate:"required,max=100"`
	PostalCode    string `json:"postal_code"    validate:"required,max=20"`
	Detail        string `json:"detail"         validate:"required,max=255"`
	IsDefault     *bool  `json:"is_default"`
}

type GetAddressRequest struct {
	ID     int64 `json:"id"      validate:"required"`
	UserID int64 `json:"user_id" validate:"required"`
}

type ListAddressesRequest struct {
	UserID int64 `json:"user_id" validate:"required"`
}

type DeleteAddressRequest struct {
	ID     int64 `json:"id"      validate:"required"`
	UserID int64 `json:"user_id" validate:"required"`
}

type SetDefaultAddressRequest struct {
	ID     int64 `json:"id"      validate:"required"`
	UserID int64 `json:"user_id" validate:"required"`
}
