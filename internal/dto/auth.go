package dto

import (
	"time"

	"gorm.io/gorm"
)

type UserAuth struct {
	ID              int64
	Username        string
	Name            string
	AvatarURL       string
	Bio             string
	IsAdmin         bool
	Email           string
	EmailVerifiedAt *time.Time
	TokenVersion    int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt
}
