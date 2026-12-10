package dto

import "time"

type CategoryResponse struct {
	ID        int64              `json:"id"`
	Name      string             `json:"name"`
	Slug      string             `json:"slug"`
	ParentID  *int64             `json:"parent_id"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Children  []CategoryResponse `json:"children,omitempty"`
}

type CreateCategoryRequest struct {
	Name     string `json:"name"      validate:"required,max=100"`
	Slug     string `json:"slug"      validate:"required,max=100"`
	ParentID *int64 `json:"parent_id"`
}

type UpdateCategoryRequest struct {
	ID       int64  `json:"-"         validate:"required"`
	Name     string `json:"name"      validate:"required,max=100"`
	Slug     string `json:"slug"      validate:"required,max=100"`
	ParentID *int64 `json:"parent_id"`
}

type GetCategoryRequest struct {
	ID int64 `json:"id" validate:"required"`
}

type DeleteCategoryRequest struct {
	ID int64 `json:"id" validate:"required"`
}
