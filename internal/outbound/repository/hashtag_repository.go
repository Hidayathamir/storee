package repository

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:generate moq -out=../../mock/MockRepositoryHashtag.go -pkg=mock . HashtagRepository

type HashtagRepository interface {
	UpsertByNames(ctx context.Context, db *gorm.DB, hashtagList *entity.HashtagList) error
	FindByName(ctx context.Context, db *gorm.DB, hashtag *entity.Hashtag, name string) error
	ReplaceImageHashtags(ctx context.Context, db *gorm.DB, imageID int64, hashtagIDs []int64) error
	DeleteImageHashtagsByImageID(ctx context.Context, db *gorm.DB, imageID int64) error
	FindImagesByHashtagID(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, hashtagID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
}

var _ HashtagRepository = &HashtagRepositoryImpl{}

type HashtagRepositoryImpl struct {
	Cfg *config.Config
}

func NewHashtagRepository(cfg *config.Config) *HashtagRepositoryImpl {
	return &HashtagRepositoryImpl{
		Cfg: cfg,
	}
}

// UpsertByNames inserts the rows whose names are new and replaces hashtagList
// with the stored rows, ids included. The unique index on name makes the
// conflict a no-op, so concurrent confirms of the same tag converge on one row.
func (r *HashtagRepositoryImpl) UpsertByNames(ctx context.Context, db *gorm.DB, hashtagList *entity.HashtagList) error {
	if len(*hashtagList) == 0 {
		return nil
	}

	names := make([]string, 0, len(*hashtagList))
	for _, hashtag := range *hashtagList {
		names = append(names, hashtag.Name)
	}

	err := db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(hashtagList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*HashtagRepositoryImpl).UpsertByNames")
	}

	whereName, argsName := column.Name.In(names)
	stored := entity.HashtagList{}
	err = db.WithContext(ctx).
		Where(whereName, argsName).
		Order(column.ID.Str()).
		Find(&stored).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*HashtagRepositoryImpl).UpsertByNames")
	}

	*hashtagList = stored

	return nil
}

func (r *HashtagRepositoryImpl) FindByName(ctx context.Context, db *gorm.DB, hashtag *entity.Hashtag, name string) error {
	whereName, argsName := column.Name.Eq(name)
	err := db.WithContext(ctx).Where(whereName, argsName).Take(hashtag).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*HashtagRepositoryImpl).FindByName")
	}
	return nil
}

// ReplaceImageHashtags makes the image's links exactly hashtagIDs. Rewriting
// rather than diffing keeps a caption edit a single delete plus one insert.
func (r *HashtagRepositoryImpl) ReplaceImageHashtags(ctx context.Context, db *gorm.DB, imageID int64, hashtagIDs []int64) error {
	err := r.DeleteImageHashtagsByImageID(ctx, db, imageID)
	if err != nil {
		return err
	}

	if len(hashtagIDs) == 0 {
		return nil
	}

	links := make(entity.ImageHashtagList, 0, len(hashtagIDs))
	for _, hashtagID := range hashtagIDs {
		links = append(links, entity.ImageHashtag{ImageID: imageID, HashtagID: hashtagID})
	}

	err = db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&links).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*HashtagRepositoryImpl).ReplaceImageHashtags")
	}

	return nil
}

func (r *HashtagRepositoryImpl) DeleteImageHashtagsByImageID(ctx context.Context, db *gorm.DB, imageID int64) error {
	whereImage, argImage := column.ImageID.Eq(imageID)
	err := db.WithContext(ctx).
		Where(whereImage, argImage).
		Delete(&entity.ImageHashtag{}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*HashtagRepositoryImpl).DeleteImageHashtagsByImageID")
	}
	return nil
}

func (r *HashtagRepositoryImpl) FindImagesByHashtagID(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, hashtagID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	joinCondition := table.ImageHashtag + "." + column.ImageID.Str() + " = " + table.Image + "." + column.ID.Str()
	whereHashtag := table.ImageHashtag + "." + column.HashtagID.Str() + " = ?"
	whereNotDeleted := table.Image + "." + column.DeletedAt.Str() + " IS NULL"

	// created_at and id exist on both joined tables, so every ordering and
	// keyset column is qualified with the images table.
	query := db.WithContext(ctx).
		Table(table.Image).
		Select(table.Image+".*").
		Joins("JOIN "+table.ImageHashtag+" ON "+joinCondition).
		Where(whereHashtag, hashtagID).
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
		return errkit.AddFuncName(err, "repository.(*HashtagRepositoryImpl).FindImagesByHashtagID")
	}
	return nil
}
