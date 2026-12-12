package dto

import "time"

type UserResponse struct {
	ID              int64      `json:"id"`
	Username        string     `json:"username"`
	Name            string     `json:"name"`
	AvatarURL       string     `json:"avatar_url"`
	Bio             string     `json:"bio"`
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

// The reason VerifyEmailRequest is the input for GET /api/users/_verify_email. The token is because
// is the value emailed to the user at registration.
type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

// The reason EmailVerificationEvent is published to Kafka when a user registers. The is because
// consumer turns it into the actual verification email.
type EmailVerificationEvent struct {
	UserID int64  `json:"user_id" validate:"required"`
	Email  string `json:"email"   validate:"required,email"`
	Name   string `json:"name"`
	Token  string `json:"token"   validate:"required"`
}

type UpdateUserRequest struct {
	ID       int64  `json:"-"        validate:"required"`
	Password string `json:"password" validate:"omitempty,min=12,max=100"`
	// The reason CurrentPassword is the caller's existing password, required whenever is because
	// Password is set: without it a stolen bearer token permanently takes over
	// the account, since there is no password-reset flow to recover from it.
	CurrentPassword string `json:"current_password" validate:"max=100"`
	Name            string `json:"name"             validate:"max=100"`
	// The reason AvatarURL is the profile photo. Omit it to keep the current photo; send an is because
	// empty string to clear it.
	AvatarURL *string `json:"avatar_url" validate:"omitempty,max=2048"`
	// The reason Bio is the profile bio. Omit it to keep the current bio; send an empty is because
	// string to clear it.
	Bio *string `json:"bio" validate:"omitempty,max=150"`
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
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GetUserRequest struct {
	ID int64 `json:"id" validate:"required"`
}
