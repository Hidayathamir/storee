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

//go:generate moq -out=../../mock/MockRepositoryStoryView.go -pkg=mock . StoryViewRepository

type StoryViewRepository interface {
	CreateIfAbsent(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error)
	FindSeenStoryIDsByViewerID(ctx context.Context, db *gorm.DB, storyIDs []int64, viewerID int64) ([]int64, error)
	FindViewersByStoryID(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
}

var _ StoryViewRepository = &StoryViewRepositoryImpl{}

type StoryViewRepositoryImpl struct {
	Cfg *config.Config
}

func NewStoryViewRepository(cfg *config.Config) *StoryViewRepositoryImpl {
	return &StoryViewRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *StoryViewRepositoryImpl) CreateIfAbsent(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
	res := db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(storyView)
	if res.Error != nil {
		return false, errkit.AddFuncName(res.Error, "repository.(*StoryViewRepositoryImpl).CreateIfAbsent")
	}
	return res.RowsAffected > 0, nil
}

func (r *StoryViewRepositoryImpl) FindSeenStoryIDsByViewerID(ctx context.Context, db *gorm.DB, storyIDs []int64, viewerID int64) ([]int64, error) {
	if len(storyIDs) == 0 {
		return []int64{}, nil
	}

	whereViewer, argViewer := column.ViewerUserID.Eq(viewerID)
	whereStories, argStories := column.StoryID.In(storyIDs)
	var seenStoryIDs []int64
	err := db.WithContext(ctx).
		Model(&entity.StoryView{}).
		Where(whereViewer, argViewer).
		Where(whereStories, argStories).
		Pluck(column.StoryID.Str(), &seenStoryIDs).Error
	if err != nil {
		return nil, errkit.AddFuncName(err, "repository.(*StoryViewRepositoryImpl).FindSeenStoryIDsByViewerID")
	}
	return seenStoryIDs, nil
}

func (r *StoryViewRepositoryImpl) FindViewersByStoryID(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	// users and story_views both carry created_at and id, so every ordering and
	// keyset column has to be qualified or Postgres rejects the join as ambiguous.
	viewCreatedAt := table.StoryView + "." + column.CreatedAt.Str()
	viewID := table.StoryView + "." + column.ID.Str()
	selectColumns := table.User + "." + column.ID.Str() + " AS user_id, " +
		table.User + "." + column.Username.Str() + ", " +
		table.User + "." + column.Name.Str() + ", " +
		table.User + "." + column.AvatarURL.Str() + ", " +
		viewID + " AS story_view_id, " +
		viewCreatedAt + " AS seen_at"
	joinUser := " join " + table.User + " on " +
		table.User + "." + column.ID.Str() + " = " +
		table.StoryView + "." + column.ViewerUserID.Str()
	whereUserNotDeleted := table.User + "." + column.DeletedAt.Str() + " IS NULL"

	query := db.WithContext(ctx).
		Table(table.StoryView).
		Select(selectColumns).
		Joins(joinUser).
		Where(whereUserNotDeleted).
		Where(column.StoryID.Eq(storyID)).
		Order(viewCreatedAt + " DESC").
		Order(viewID + " DESC").
		Limit(limit)

	if cursorID > 0 {
		keyset := "(" + viewCreatedAt + ", " + viewID + ") < (?, ?)"
		query = query.Where(keyset, cursorCreatedAt, cursorID)
	}

	err := query.Find(storyViewerList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*StoryViewRepositoryImpl).FindViewersByStoryID")
	}
	return nil
}
