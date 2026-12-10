package repository

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryComment.go -pkg=mock . CommentRepository

type CommentRepository interface {
	Create(ctx context.Context, db *gorm.DB, comment *entity.Comment) error
	FindByID(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error
	FindTopLevelByImageID(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
	FindRepliesByParentIDs(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error
	DeleteByID(ctx context.Context, db *gorm.DB, comment *entity.Comment) error
	DeleteRepliesByParentID(ctx context.Context, db *gorm.DB, parentCommentID int64) (int64, error)
	UpdateCommentByID(ctx context.Context, db *gorm.DB, id int64, text string) error
}

var _ CommentRepository = &CommentRepositoryImpl{}

type CommentRepositoryImpl struct {
	Cfg *config.Config
}

func NewCommentRepository(cfg *config.Config) *CommentRepositoryImpl {
	return &CommentRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *CommentRepositoryImpl) Create(ctx context.Context, db *gorm.DB, comment *entity.Comment) error {
	err := db.WithContext(ctx).Create(comment).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CommentRepositoryImpl).Create")
	}
	return nil
}

func (r *CommentRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(comment).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*CommentRepositoryImpl).FindByID")
	}
	return nil
}

func (r *CommentRepositoryImpl) FindTopLevelByImageID(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, imageID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	query := db.WithContext(ctx).
		Where(column.ImageID.Eq(imageID)).
		Where(column.ParentCommentID.IsNull()).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)

	if cursorID > 0 {
		whereKeyset, argCreatedAt, argID := column.KeysetBefore(cursorCreatedAt, cursorID)
		query = query.Where(whereKeyset, argCreatedAt, argID)
	}

	err := query.Find(commentList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CommentRepositoryImpl).FindTopLevelByImageID")
	}
	return nil
}

func (r *CommentRepositoryImpl) FindRepliesByParentIDs(ctx context.Context, db *gorm.DB, commentList *entity.CommentList, parentIDs []int64) error {
	if len(parentIDs) == 0 {
		return nil
	}

	whereParentIDs, argParentIDs := column.ParentCommentID.In(parentIDs)

	err := db.WithContext(ctx).
		Where(whereParentIDs, argParentIDs).
		Order(column.CreatedAt.Str()).
		Order(column.ID.Str()).
		Find(commentList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CommentRepositoryImpl).FindRepliesByParentIDs")
	}
	return nil
}

func (r *CommentRepositoryImpl) DeleteByID(ctx context.Context, db *gorm.DB, comment *entity.Comment) error {
	err := db.WithContext(ctx).Delete(comment).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CommentRepositoryImpl).DeleteByID")
	}
	return nil
}

func (r *CommentRepositoryImpl) DeleteRepliesByParentID(ctx context.Context, db *gorm.DB, parentCommentID int64) (int64, error) {
	whereParentCommentID, argParentCommentID := column.ParentCommentID.Eq(parentCommentID)

	res := db.WithContext(ctx).
		Where(whereParentCommentID, argParentCommentID).
		Delete(&entity.Comment{})
	if res.Error != nil {
		return 0, errkit.AddFuncName(res.Error, "repository.(*CommentRepositoryImpl).DeleteRepliesByParentID")
	}
	return res.RowsAffected, nil
}

func (r *CommentRepositoryImpl) UpdateCommentByID(ctx context.Context, db *gorm.DB, id int64, text string) error {
	whereID, argID := column.ID.Eq(id)

	res := db.WithContext(ctx).
		Model(&entity.Comment{}).
		Where(whereID, argID).
		Update(column.Comment.Str(), text)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*CommentRepositoryImpl).UpdateCommentByID")
	}
	return nil
}
