package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:generate moq -out=../../mock/MockRepositoryFollow.go -pkg=mock . FollowRepository

type FollowRepository interface {
	Create(ctx context.Context, db *gorm.DB, follow *entity.Follow) error
	FindByFollowingID(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64) error
	FindFollowersByFollowingID(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
	FindFollowingsByFollowerID(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
	DeleteByFollowerIDAndFollowingID(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error)
}

var _ FollowRepository = &FollowRepositoryImpl{}

type FollowRepositoryImpl struct {
	Cfg *config.Config
}

func NewFollowRepository(cfg *config.Config) *FollowRepositoryImpl {
	return &FollowRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *FollowRepositoryImpl) Create(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
	// The active-edge unique index on (follower_id, following_id) makes a repeat
	// follow a no-op: without this, every duplicate insert becomes its own
	// follower/following count increment that no unfollow can net out.
	result := db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(follow)
	if result.Error != nil {
		return errkit.AddFuncName(result.Error, "repository.(*FollowRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		return errkit.AddFuncName(ErrAlreadyExists, "repository.(*FollowRepositoryImpl).Create")
	}
	return nil
}

func (r *FollowRepositoryImpl) FindByFollowingID(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64) error {
	err := db.WithContext(ctx).Where(column.FollowingID.Eq(followingID)).Find(followList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FollowRepositoryImpl).FindByFollowingID")
	}
	return nil
}

func (r *FollowRepositoryImpl) FindFollowersByFollowingID(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	query := db.WithContext(ctx).
		Where(column.FollowingID.Eq(followingID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)

	if cursorID > 0 {
		whereKeyset, argCreatedAt, argID := column.KeysetBefore(cursorCreatedAt, cursorID)
		query = query.Where(whereKeyset, argCreatedAt, argID)
	}

	err := query.Find(followList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FollowRepositoryImpl).FindFollowersByFollowingID")
	}
	return nil
}

func (r *FollowRepositoryImpl) DeleteByFollowerIDAndFollowingID(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error) {
	whereFollower, argFollower := column.FollowerID.Eq(followerID)
	whereFollowing, argFollowing := column.FollowingID.Eq(followingID)
	result := db.WithContext(ctx).
		Where(whereFollower, argFollower).
		Where(whereFollowing, argFollowing).
		Delete(&entity.Follow{})
	if result.Error != nil {
		return 0, errkit.AddFuncName(result.Error, "repository.(*FollowRepositoryImpl).DeleteByFollowerIDAndFollowingID")
	}
	return result.RowsAffected, nil
}

func (r *FollowRepositoryImpl) FindFollowingsByFollowerID(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	query := db.WithContext(ctx).
		Where(column.FollowerID.Eq(followerID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)

	if cursorID > 0 {
		whereKeyset, argCreatedAt, argID := column.KeysetBefore(cursorCreatedAt, cursorID)
		query = query.Where(whereKeyset, argCreatedAt, argID)
	}

	err := query.Find(followList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FollowRepositoryImpl).FindFollowingsByFollowerID")
	}
	return nil
}
