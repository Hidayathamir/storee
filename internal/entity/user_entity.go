package entity

import (
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID                         int64          `gorm:"column:id;primaryKey"`
	Username                   string         `gorm:"column:username"`
	Password                   string         `gorm:"column:password"`
	Name                       string         `gorm:"column:name"`
	Email                      string         `gorm:"column:email"`
	EmailVerifiedAt            *time.Time     `gorm:"column:email_verified_at"`
	VerificationToken          string         `gorm:"column:verification_token"`
	VerificationTokenExpiresAt *time.Time     `gorm:"column:verification_token_expires_at"`
	VerificationSentAt         *time.Time     `gorm:"column:verification_sent_at"`
	PasswordResetSentAt        *time.Time     `gorm:"column:password_reset_sent_at"`
	AvatarURL                  string         `gorm:"column:avatar_url"`
	Bio                        string         `gorm:"column:bio"`
	IsAdmin                    bool           `gorm:"column:is_admin"`
	BannedAt                   *time.Time     `gorm:"column:banned_at"`
	BanReason                  string         `gorm:"column:ban_reason"`
	BannedBy                   *int64         `gorm:"column:banned_by"`
	TokenVersion               int64          `gorm:"column:token_version"`
	CreatedAt                  time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt                  time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt                  gorm.DeletedAt `gorm:"column:deleted_at"`
	UpdateFields               []string       `gorm:"-"`
	ExpectedTokenVersion       *int64         `gorm:"-"`
	ExpectedVerificationToken  *string        `gorm:"-"                                    json:"-"`
}

func (u *User) TableName() string {
	return table.User
}

func (u *User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}

func (u *User) ValidatePassword(password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	if err != nil {
		return errkit.AddFuncName(err, "entity.(*User).ValidatePassword")
	}

	return nil
}

type UserList []User

// ShopStats holds the public numbers of one shop.
type ShopStats struct {
	ProductCount  int64   `gorm:"column:product_count"`
	FollowerCount int64   `gorm:"column:follower_count"`
	ReviewCount   int64   `gorm:"column:review_count"`
	AverageRating float64 `gorm:"column:average_rating"`
}
