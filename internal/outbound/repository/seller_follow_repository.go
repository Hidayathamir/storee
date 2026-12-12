package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositorySellerFollow.go -pkg=mock . SellerFollowRepository

type SellerFollowRepository interface {
	Create(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow) error
	DeleteByFollowerIDAndFollowingID(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error)
	FindByFollowerIDAndFollowingID(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow, followerID int64, followingID int64) error
	FindPageFollowers(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followingID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	FindPageFollowing(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followerID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
}

var _ SellerFollowRepository = &SellerFollowRepositoryImpl{}

type SellerFollowRepositoryImpl struct {
	Cfg *config.Config
}

func NewSellerFollowRepository(cfg *config.Config) *SellerFollowRepositoryImpl {
	return &SellerFollowRepositoryImpl{
		Cfg: cfg,
	}
}
