package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:generate moq -out=../../mock/MockRepositorySaved.go -pkg=mock . SavedRepository

type SavedRepository interface {
	Create(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error
	DeleteByUserIDAndImageID(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error)
	FindImagesByUserID(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
}

var _ SavedRepository = &SavedRepositoryImpl{}

type SavedRepositoryImpl struct {
	Cfg *config.Config
}

func NewSavedRepository(cfg *config.Config) *SavedRepositoryImpl {
	return &SavedRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *SavedRepositoryImpl) Create(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error {
	// The unique (user_id, image_id) constraint makes a repeat save a no-op, so
	// saving twice returns success without creating a duplicate edge.
	result := db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(savedPost)
	if result.Error != nil {
		return errkit.AddFuncName(result.Error, "repository.(*SavedRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		return errkit.AddFuncName(ErrAlreadyExists, "repository.(*SavedRepositoryImpl).Create")
	}
	return nil
}

func (r *SavedRepositoryImpl) DeleteByUserIDAndImageID(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
	whereUser, argUser := column.UserID.Eq(userID)
	whereImage, argImage := column.ImageID.Eq(imageID)
	result := db.WithContext(ctx).
		Where(whereUser, argUser).
		Where(whereImage, argImage).
		Delete(&entity.SavedPost{})
	if result.Error != nil {
		return 0, errkit.AddFuncName(result.Error, "repository.(*SavedRepositoryImpl).DeleteByUserIDAndImageID")
	}
	return result.RowsAffected, nil
}

func (r *SavedRepositoryImpl) FindImagesByUserID(ctx context.Context, db *gorm.DB, savedImageList *entity.SavedImageList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	selectColumns := table.Image + ".*, " +
		table.SavedPost + "." + column.ID.Str() + " AS saved_post_id, " +
		table.SavedPost + "." + column.CreatedAt.Str() + " AS saved_at"

	joinCondition := table.SavedPost + "." + column.ImageID.Str() + " = " + table.Image + "." + column.ID.Str()

	whereUser := table.SavedPost + "." + column.UserID.Str() + " = ?"
	whereImageNotDeleted := table.Image + "." + column.DeletedAt.Str() + " IS NULL"

	query := db.WithContext(ctx).
		Table(table.Image).
		Select(selectColumns).
		Joins("JOIN "+table.SavedPost+" ON "+joinCondition).
		Where(whereUser, userID).
		Where(whereImageNotDeleted).
		Order(table.SavedPost + "." + column.CreatedAt.Desc()).
		Order(table.SavedPost + "." + column.ID.Desc()).
		Limit(limit)

	if cursorID > 0 {
		// Keyset on the save edge, not the image, so ordering and paging match.
		whereKeyset := "(" + table.SavedPost + "." + column.CreatedAt.Str() + ", " + table.SavedPost + "." + column.ID.Str() + ") < (?, ?)"
		query = query.Where(whereKeyset, cursorCreatedAt, cursorID)
	}

	err := query.Find(savedImageList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*SavedRepositoryImpl).FindImagesByUserID")
	}
	return nil
}
