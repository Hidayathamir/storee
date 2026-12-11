package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

// The reason Create uses ON CONFLICT DO NOTHING is because a repeated follow is a no-op for the same follower and seller, so the unique index absorbs the race instead of surfacing a conflict.
func (r *SellerFollowRepositoryImpl) Create(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow) error {
	result := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(follow)
	if result.Error != nil {
		if isForeignKeyViolation(result.Error) {
			err := errkit.SetCode(result.Error, http.StatusNotFound)
			return errkit.AddFuncName(err, "repository.(*SellerFollowRepositoryImpl).Create")
		}
		return errkit.AddFuncName(result.Error, "repository.(*SellerFollowRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		existing := entity.SellerFollow{}
		if err := r.FindByFollowerIDAndFollowingID(ctx, db, &existing, follow.FollowerID, follow.FollowingID); err != nil {
			return errkit.AddFuncName(err, "repository.(*SellerFollowRepositoryImpl).Create")
		}
		*follow = existing
	}
	return nil
}

func (r *SellerFollowRepositoryImpl) DeleteByFollowerIDAndFollowingID(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error) {
	res := db.WithContext(ctx).
		Where(column.FollowerID.Eq(followerID)).
		Where(column.FollowingID.Eq(followingID)).
		Delete(&entity.SellerFollow{})
	if res.Error != nil {
		return 0, errkit.AddFuncName(res.Error, "repository.(*SellerFollowRepositoryImpl).DeleteByFollowerIDAndFollowingID")
	}
	return res.RowsAffected, nil
}

func (r *SellerFollowRepositoryImpl) FindByFollowerIDAndFollowingID(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow, followerID int64, followingID int64) error {
	err := db.WithContext(ctx).
		Where(column.FollowerID.Eq(followerID)).
		Where(column.FollowingID.Eq(followingID)).
		Take(follow).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*SellerFollowRepositoryImpl).FindByFollowerIDAndFollowingID")
	}
	return nil
}

func (r *SellerFollowRepositoryImpl) FindPageFollowers(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followingID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Model(&entity.SellerFollow{}).
		Where(column.FollowingID.Eq(followingID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(followList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*SellerFollowRepositoryImpl).FindPageFollowers")
	}
	return nil
}

func (r *SellerFollowRepositoryImpl) FindPageFollowing(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followerID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Model(&entity.SellerFollow{}).
		Where(column.FollowerID.Eq(followerID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(followList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*SellerFollowRepositoryImpl).FindPageFollowing")
	}
	return nil
}
