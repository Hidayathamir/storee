package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryUser.go -pkg=mock . UserRepository

type UserRepository interface {
	Create(ctx context.Context, db *gorm.DB, user *entity.User) error
	Update(ctx context.Context, db *gorm.DB, user *entity.User) error
	CountByUsername(ctx context.Context, db *gorm.DB, username string) (int64, error)
	FindByID(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error
	FindBanned(ctx context.Context, db *gorm.DB, userList *entity.UserList, beforeID int64, limit int) error
	FindShopStats(ctx context.Context, db *gorm.DB, stats *entity.ShopStats, sellerID int64) error
	FindByUsername(ctx context.Context, db *gorm.DB, user *entity.User, username string) error
	FindByVerificationToken(ctx context.Context, db *gorm.DB, user *entity.User, token string) error
	FindByEmailForUpdate(ctx context.Context, db *gorm.DB, user *entity.User, email string) error
	FindByIDs(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error
	FindByUsernames(ctx context.Context, db *gorm.DB, userList *entity.UserList, usernames []string) error
}

var _ UserRepository = &UserRepositoryImpl{}

type UserRepositoryImpl struct {
	Cfg *config.Config
}

func NewUserRepository(cfg *config.Config) *UserRepositoryImpl {
	return &UserRepositoryImpl{
		Cfg: cfg,
	}
}
