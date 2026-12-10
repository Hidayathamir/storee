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

//go:generate moq -out=../../mock/MockRepositoryImageTag.go -pkg=mock . ImageTagRepository

type ImageTagRepository interface {
	ReplaceImageTags(ctx context.Context, db *gorm.DB, imageID int64, tagList entity.ImageTagList) error
	DeleteByImageID(ctx context.Context, db *gorm.DB, imageID int64) error
	FindByImageID(ctx context.Context, db *gorm.DB, tagList *entity.ImageTagList, imageID int64) error
	FindImagesByTaggedUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, taggedUserID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
}

var _ ImageTagRepository = &ImageTagRepositoryImpl{}

type ImageTagRepositoryImpl struct {
	Cfg *config.Config
}

func NewImageTagRepository(cfg *config.Config) *ImageTagRepositoryImpl {
	return &ImageTagRepositoryImpl{
		Cfg: cfg,
	}
}

// ReplaceImageTags makes the image's tag set exactly tagList. Rewriting instead
// of diffing keeps an edit a single delete plus one insert.
func (r *ImageTagRepositoryImpl) ReplaceImageTags(ctx context.Context, db *gorm.DB, imageID int64, tagList entity.ImageTagList) error {
	err := r.DeleteByImageID(ctx, db, imageID)
	if err != nil {
		return err
	}

	if len(tagList) == 0 {
		return nil
	}

	err = db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&tagList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ImageTagRepositoryImpl).ReplaceImageTags")
	}
	return nil
}

func (r *ImageTagRepositoryImpl) DeleteByImageID(ctx context.Context, db *gorm.DB, imageID int64) error {
	whereImage, argImage := column.ImageID.Eq(imageID)
	err := db.WithContext(ctx).
		Where(whereImage, argImage).
		Delete(&entity.ImageTag{}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ImageTagRepositoryImpl).DeleteByImageID")
	}
	return nil
}

func (r *ImageTagRepositoryImpl) FindByImageID(ctx context.Context, db *gorm.DB, tagList *entity.ImageTagList, imageID int64) error {
	whereImage, argImage := column.ImageID.Eq(imageID)
	err := db.WithContext(ctx).
		Where(whereImage, argImage).
		Order(column.ID.Str()).
		Find(tagList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ImageTagRepositoryImpl).FindByImageID")
	}
	return nil
}

func (r *ImageTagRepositoryImpl) FindImagesByTaggedUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, taggedUserID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	joinCondition := table.ImageTag + "." + column.ImageID.Str() + " = " + table.Image + "." + column.ID.Str()
	whereTagged := table.ImageTag + "." + column.TaggedUserID.Str() + " = ?"
	whereNotDeleted := table.Image + "." + column.DeletedAt.Str() + " IS NULL"

	// created_at and id exist on both joined tables, so every ordering and
	// keyset column is qualified with the images table.
	query := db.WithContext(ctx).
		Table(table.Image).
		Select(table.Image+".*").
		Joins("JOIN "+table.ImageTag+" ON "+joinCondition).
		Where(whereTagged, taggedUserID).
		Where(whereNotDeleted).
		Order(table.Image + "." + column.CreatedAt.Desc()).
		Order(table.Image + "." + column.ID.Desc()).
		Limit(limit)

	if cursorID > 0 {
		whereKeyset := "(" + table.Image + "." + column.CreatedAt.Str() + ", " + table.Image + "." + column.ID.Str() + ") < (?, ?)"
		query = query.Where(whereKeyset, cursorCreatedAt, cursorID)
	}

	err := query.Find(imageList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ImageTagRepositoryImpl).FindImagesByTaggedUserID")
	}
	return nil
}
