package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:generate moq -out=../../mock/MockRepositoryCommentLike.go -pkg=mock . CommentLikeRepository

type CommentLikeRepository interface {
	Create(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error
	DeleteByUserIDAndCommentID(ctx context.Context, db *gorm.DB, userID int64, commentID int64) (int64, error)
	CountByCommentIDs(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error)
	FindLikedCommentIDs(ctx context.Context, db *gorm.DB, userID int64, commentIDs []int64) (map[int64]struct{}, error)
}

var _ CommentLikeRepository = &CommentLikeRepositoryImpl{}

type CommentLikeRepositoryImpl struct {
	Cfg *config.Config
}

func NewCommentLikeRepository(cfg *config.Config) *CommentLikeRepositoryImpl {
	return &CommentLikeRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *CommentLikeRepositoryImpl) Create(ctx context.Context, db *gorm.DB, commentLike *entity.CommentLike) error {
	// The unique(user_id, comment_id) index makes a repeat like a no-op:
	// liking is idempotent and nothing downstream counts a second edge.
	err := db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(commentLike).
		Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CommentLikeRepositoryImpl).Create")
	}
	return nil
}

func (r *CommentLikeRepositoryImpl) DeleteByUserIDAndCommentID(ctx context.Context, db *gorm.DB, userID int64, commentID int64) (int64, error) {
	whereUser, argUser := column.UserID.Eq(userID)
	whereComment, argComment := column.CommentID.Eq(commentID)
	result := db.WithContext(ctx).
		Where(whereUser, argUser).
		Where(whereComment, argComment).
		Delete(&entity.CommentLike{})
	if result.Error != nil {
		return 0, errkit.AddFuncName(result.Error, "repository.(*CommentLikeRepositoryImpl).DeleteByUserIDAndCommentID")
	}
	return result.RowsAffected, nil
}

func (r *CommentLikeRepositoryImpl) CountByCommentIDs(ctx context.Context, db *gorm.DB, commentIDs []int64) (map[int64]int64, error) {
	counts := map[int64]int64{}
	if len(commentIDs) == 0 {
		return counts, nil
	}

	type commentCount struct {
		CommentID int64 `gorm:"column:comment_id"`
		Count     int64 `gorm:"column:count"`
	}

	whereCommentIDs, argCommentIDs := column.CommentID.In(commentIDs)
	rows := []commentCount{}
	err := db.WithContext(ctx).
		Model(&entity.CommentLike{}).
		Select(column.CommentID.Str()+", count(*) as count").
		Where(whereCommentIDs, argCommentIDs).
		Group(column.CommentID.Str()).
		Scan(&rows).
		Error
	if err != nil {
		return nil, errkit.AddFuncName(err, "repository.(*CommentLikeRepositoryImpl).CountByCommentIDs")
	}

	for _, row := range rows {
		counts[row.CommentID] = row.Count
	}
	return counts, nil
}

func (r *CommentLikeRepositoryImpl) FindLikedCommentIDs(ctx context.Context, db *gorm.DB, userID int64, commentIDs []int64) (map[int64]struct{}, error) {
	liked := map[int64]struct{}{}
	if len(commentIDs) == 0 {
		return liked, nil
	}

	whereUser, argUser := column.UserID.Eq(userID)
	whereCommentIDs, argCommentIDs := column.CommentID.In(commentIDs)
	ids := []int64{}
	err := db.WithContext(ctx).
		Model(&entity.CommentLike{}).
		Select(column.CommentID.Str()).
		Where(whereUser, argUser).
		Where(whereCommentIDs, argCommentIDs).
		Scan(&ids).
		Error
	if err != nil {
		return nil, errkit.AddFuncName(err, "repository.(*CommentLikeRepositoryImpl).FindLikedCommentIDs")
	}

	for _, id := range ids {
		liked[id] = struct{}{}
	}
	return liked, nil
}
