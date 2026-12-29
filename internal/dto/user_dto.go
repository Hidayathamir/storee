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

// ForgotPasswordRequest asks for an email with a link to choose a new password.
type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
}

// PasswordResetEvent carries no token, because it stays in the outbox and in Kafka.
type PasswordResetEvent struct {
	UserID    int64 `json:"user_id"    validate:"required"`
	ExpiresAt int64 `json:"expires_at" validate:"required"`
}

// ResetPasswordRequest carries the token of the emailed link.
type ResetPasswordRequest struct {
	Token    string `json:"token"    validate:"required,max=255"`
	Password string `json:"password" validate:"required,min=12,max=100"`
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

type BanUserRequest struct {
	AdminID int64  `json:"-"      validate:"required"`
	UserID  int64  `json:"-"      validate:"required,min=1"`
	Reason  string `json:"reason" validate:"required,max=500"`
}

type UnbanUserRequest struct {
	UserID int64 `json:"-" validate:"required,min=1"`
}

// ListBannedUsersRequest lists banned users, newest account first. BeforeID is the id
// of the last user of the previous page.
type ListBannedUsersRequest struct {
	BeforeID int64 `json:"before_id" validate:"min=0"`
	Limit    int   `json:"limit"     validate:"min=0"`
}

type BannedUserResponse struct {
	ID        int64      `json:"id"`
	Username  string     `json:"username"`
	Name      string     `json:"name"`
	AvatarURL string     `json:"avatar_url"`
	Reason    string     `json:"reason"`
	BannedAt  *time.Time `json:"banned_at"`
}

type ListBannedUsersResponse struct {
	Items   []BannedUserResponse `json:"items"`
	HasMore bool                 `json:"has_more"`
}
