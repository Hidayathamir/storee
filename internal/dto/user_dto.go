package dto

import (
	"io"
	"time"
)

type UserResponse struct {
	ID              int64      `json:"id"`
	Username        string     `json:"username"`
	Name            string     `json:"name"`
	AvatarURL       string     `json:"avatar_url"`
	Bio             string     `json:"bio"`
	IsSeller        bool       `json:"is_seller"`
	IsAdmin         bool       `json:"is_admin"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type VerifyUserRequest struct {
	Token string `validate:"required"`
}

type RegisterUserRequest struct {
	Username string `json:"username" validate:"required,max=100"`
	Password string `json:"password" validate:"required,min=12,max=100"`
	Name     string `json:"name"     validate:"required,max=100"`
	Email    string `json:"email"    validate:"required,email,max=255"`
}

// ResendVerificationRequest identifies the mailbox for a replacement link.
type ResendVerificationRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
}

// VerifyEmailRequest carries the current verification link token.
type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

// EmailVerificationEvent is published to Kafka when a user registers. The
// consumer turns it into the actual verification email.
type EmailVerificationEvent struct {
	UserID int64  `json:"user_id" validate:"required"`
	Email  string `json:"email"   validate:"required,email"`
	Name   string `json:"name"`
	Token  string `json:"token"   validate:"required"`
}

type UpdateUserRequest struct {
	ID              int64   `json:"-"                validate:"required"`
	Password        string  `json:"password"         validate:"omitempty,min=12,max=100"`
	CurrentPassword string  `json:"current_password" validate:"max=100"`
	Name            string  `json:"name"             validate:"max=100"`
	AvatarURL       *string `json:"avatar_url"       validate:"omitempty,max=2048"`
	Bio             *string `json:"bio"              validate:"omitempty,max=150"`
}

type LoginUserRequest struct {
	Username string `json:"username" validate:"required,max=100"`
	Password string `json:"password" validate:"required,max=100"`
}

type UserLoginResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	IsSeller  bool      `json:"is_seller"`
	IsAdmin   bool      `json:"is_admin"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GetUserRequest struct {
	ID int64 `json:"id" validate:"required"`
}

type LogoutUserRequest struct {
	ID int64 `json:"-" validate:"required"`
}

// UploadAvatarRequest is the file payload for one authenticated avatar upload.
type UploadAvatarRequest struct {
	UserID      int64     `json:"-" validate:"required"`
	Filename    string    `json:"-"`
	ContentType string    `json:"-"`
	Size        int64     `json:"-"`
	Body        io.Reader `json:"-"`
}
