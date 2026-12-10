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
)

//go:generate moq -out=../../mock/MockRepositoryStory.go -pkg=mock . StoryRepository

type StoryRepository interface {
	Create(ctx context.Context, db *gorm.DB, story *entity.Story) error
	FindByID(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error
	FindActiveByUserID(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, now time.Time) error
	FindActiveFeedByFollowerID(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, now time.Time) error
	DeleteByID(ctx context.Context, db *gorm.DB, story *entity.Story) error
}

var _ StoryRepository = &StoryRepositoryImpl{}

type StoryRepositoryImpl struct {
	Cfg *config.Config
}

func NewStoryRepository(cfg *config.Config) *StoryRepositoryImpl {
	return &StoryRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *StoryRepositoryImpl) Create(ctx context.Context, db *gorm.DB, story *entity.Story) error {
	err := db.WithContext(ctx).Create(story).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*StoryRepositoryImpl).Create")
	}
	return nil
}

func (r *StoryRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(story).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*StoryRepositoryImpl).FindByID")
	}
	return nil
}

func (r *StoryRepositoryImpl) FindActiveByUserID(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, now time.Time) error {
	whereExpires, argExpires := column.ExpiresAt.Gt(now)
	err := db.WithContext(ctx).
		Where(column.UserID.Eq(userID)).
		Where(whereExpires, argExpires).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Find(storyList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*StoryRepositoryImpl).FindActiveByUserID")
	}
	return nil
}

func (r *StoryRepositoryImpl) FindActiveFeedByFollowerID(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, now time.Time) error {
	following := db.WithContext(ctx).
		Table(table.Follow).
		Select(column.FollowingID.Str()).
		Where(column.FollowerID.Eq(followerID)).
		Where(column.DeletedAt.IsNull())

	whereIn, argsIn := column.UserID.InSubquery(following)
	authors := db.WithContext(ctx).
		Where(column.UserID.Eq(followerID)).
		Or(whereIn, argsIn)

	whereExpires, argExpires := column.ExpiresAt.Gt(now)
	err := db.WithContext(ctx).
		Where(whereExpires, argExpires).
		Where(authors).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Find(storyList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*StoryRepositoryImpl).FindActiveFeedByFollowerID")
	}
	return nil
}

func (r *StoryRepositoryImpl) DeleteByID(ctx context.Context, db *gorm.DB, story *entity.Story) error {
	err := db.WithContext(ctx).Delete(story).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*StoryRepositoryImpl).DeleteByID")
	}
	return nil
}
