package dto

import "time"

type SellerPublicUserResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	Bio       string    `json:"bio"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FollowSellerRequest struct {
	FollowerID  int64 `json:"-" validate:"required"`
	FollowingID int64 `json:"-" validate:"required"`
}

type UnfollowSellerRequest struct {
	FollowerID  int64 `json:"-" validate:"required"`
	FollowingID int64 `json:"-" validate:"required"`
}

type SellerFollowResponse struct {
	ID          int64     `json:"id"`
	FollowerID  int64     `json:"follower_id"`
	FollowingID int64     `json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListSellerFollowsRequest struct {
	UserID int64  `json:"-"      validate:"required"`
	Cursor string `json:"cursor"`
	Limit  int    `json:"limit"  validate:"min=0"`
}

type ListSellerFollowersResponse struct {
	Items      []SellerPublicUserResponse `json:"items"`
	NextCursor string                     `json:"next_cursor"`
	HasMore    bool                       `json:"has_more"`
}

type ListSellerFollowingResponse struct {
	Items      []SellerPublicUserResponse `json:"items"`
	NextCursor string                     `json:"next_cursor"`
	HasMore    bool                       `json:"has_more"`
}

type SellerFollowStatusResponse struct {
	Following   bool  `json:"following"`
	FollowerID  int64 `json:"follower_id"`
	FollowingID int64 `json:"following_id"`
}

type GetSellerFollowStatusRequest struct {
	FollowerID  int64 `json:"-" validate:"required"`
	FollowingID int64 `json:"-" validate:"required"`
}
