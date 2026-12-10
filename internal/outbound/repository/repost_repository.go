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

//go:generate moq -out=../../mock/MockRepositoryRepost.go -pkg=mock . RepostRepository

type RepostRepository interface {
	Create(ctx context.Context, db *gorm.DB, repost *entity.Repost) error
	DeleteByUserIDAndImageID(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error)
	// FindImagesByUserID returns the user's own posts and the posts they
	// reposted, merged newest activity first.
	FindImagesByUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
	// FindImagesByFollowerID returns posts from the followed users, including
	// the posts those users reposted, merged newest activity first.
	FindImagesByFollowerID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
	// FindRepostedImagesByUserID returns only the user's reposts, newest first.
	FindRepostedImagesByUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error
}

var _ RepostRepository = &RepostRepositoryImpl{}

type RepostRepositoryImpl struct {
	Cfg *config.Config
}

func NewRepostRepository(cfg *config.Config) *RepostRepositoryImpl {
	return &RepostRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *RepostRepositoryImpl) Create(ctx context.Context, db *gorm.DB, repost *entity.Repost) error {
	// The unique (user_id, image_id) constraint makes a repeat repost a no-op, so
	// reposting twice returns success without creating a duplicate edge.
	result := db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(repost)
	if result.Error != nil {
		return errkit.AddFuncName(result.Error, "repository.(*RepostRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		return errkit.AddFuncName(ErrAlreadyExists, "repository.(*RepostRepositoryImpl).Create")
	}
	return nil
}

func (r *RepostRepositoryImpl) DeleteByUserIDAndImageID(ctx context.Context, db *gorm.DB, userID int64, imageID int64) (int64, error) {
	whereUser, argUser := column.UserID.Eq(userID)
	whereImage, argImage := column.ImageID.Eq(imageID)
	result := db.WithContext(ctx).
		Where(whereUser, argUser).
		Where(whereImage, argImage).
		Delete(&entity.Repost{})
	if result.Error != nil {
		return 0, errkit.AddFuncName(result.Error, "repository.(*RepostRepositoryImpl).DeleteByUserIDAndImageID")
	}
	return result.RowsAffected, nil
}

func (r *RepostRepositoryImpl) FindImagesByUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	ownPosts := ownActivitySelect() +
		"WHERE i." + column.UserID.Str() + " = ? AND i." + column.DeletedAt.Str() + " IS NULL"

	reposted := repostedActivitySelect() +
		"WHERE r." + column.UserID.Str() + " = ? AND i." + column.UserID.Str() + " <> r." + column.UserID.Str() +
		" AND i." + column.DeletedAt.Str() + " IS NULL"

	query := "SELECT * FROM (" + ownPosts + " UNION ALL " + reposted + ") AS activity"
	args := []any{userID, userID}
	query, args = appendActivityCursor(query, args, cursorCreatedAt, cursorID, limit)

	err := db.WithContext(ctx).Raw(query, args...).Scan(imageList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*RepostRepositoryImpl).FindImagesByUserID")
	}
	return nil
}

func (r *RepostRepositoryImpl) FindImagesByFollowerID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	following := "SELECT " + column.FollowingID.Str() +
		" FROM " + table.Follow +
		" WHERE " + column.FollowerID.Str() + " = ? AND " + column.DeletedAt.Str() + " IS NULL"

	ownPosts := ownActivitySelect() +
		"WHERE i." + column.UserID.Str() + " IN (" + following + ") AND i." + column.DeletedAt.Str() + " IS NULL"

	reposted := repostedActivitySelect() +
		"WHERE r." + column.UserID.Str() + " IN (" + following + ") AND i." + column.UserID.Str() + " <> r." + column.UserID.Str() +
		" AND i." + column.DeletedAt.Str() + " IS NULL"

	query := "SELECT * FROM (" + ownPosts + " UNION ALL " + reposted + ") AS activity"
	args := []any{followerID, followerID}
	query, args = appendActivityCursor(query, args, cursorCreatedAt, cursorID, limit)

	err := db.WithContext(ctx).Raw(query, args...).Scan(imageList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*RepostRepositoryImpl).FindImagesByFollowerID")
	}
	return nil
}

func (r *RepostRepositoryImpl) FindRepostedImagesByUserID(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	query := "SELECT i.*, r." + column.ID.Str() + " AS repost_id, r." + column.UserID.Str() + " AS reposted_by_user_id, " +
		"r." + column.CreatedAt.Str() + " AS reposted_at, r." + column.CreatedAt.Str() + " AS activity_created_at, " +
		"r." + column.ID.Str() + " AS activity_id" +
		" FROM " + table.Repost + " AS r" +
		" JOIN " + table.Image + " AS i ON i." + column.ID.Str() + " = r." + column.ImageID.Str() +
		" WHERE r." + column.UserID.Str() + " = ? AND i." + column.DeletedAt.Str() + " IS NULL"

	args := []any{userID}
	if cursorID != 0 {
		query += " AND (r." + column.CreatedAt.Str() + ", r." + column.ID.Str() + ") < (?, ?)"
		args = append(args, cursorCreatedAt, cursorID)
	}

	query += " ORDER BY r." + column.CreatedAt.Str() + " DESC, r." + column.ID.Str() + " DESC LIMIT ?"
	args = append(args, limit)

	err := db.WithContext(ctx).Raw(query, args...).Scan(imageList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*RepostRepositoryImpl).FindRepostedImagesByUserID")
	}
	return nil
}

func ownActivitySelect() string {
	return "SELECT i.*, 0 AS repost_id, 0 AS reposted_by_user_id, NULL AS reposted_at, " +
		"i." + column.CreatedAt.Str() + " AS activity_created_at, i." + column.ID.Str() + " AS activity_id " +
		"FROM " + table.Image + " AS i "
}

func repostedActivitySelect() string {
	return "SELECT i.*, r." + column.ID.Str() + " AS repost_id, r." + column.UserID.Str() + " AS reposted_by_user_id, " +
		"r." + column.CreatedAt.Str() + " AS reposted_at, r." + column.CreatedAt.Str() + " AS activity_created_at, " +
		"-r." + column.ID.Str() + " AS activity_id " +
		"FROM " + table.Repost + " AS r " +
		"JOIN " + table.Image + " AS i ON i." + column.ID.Str() + " = r." + column.ImageID.Str() + " "
}

// appendActivityCursor applies the merged-list keyset and page size. The
// activity id is negative for repost rows, so a zero id (not <= 0) marks the
// first page.
func appendActivityCursor(query string, args []any, cursorCreatedAt time.Time, cursorID int64, limit int) (string, []any) {
	if cursorID != 0 {
		query += " WHERE (activity_created_at, activity_id) < (?, ?)"
		args = append(args, cursorCreatedAt, cursorID)
	}
	query += " ORDER BY activity_created_at DESC, activity_id DESC LIMIT ?"
	args = append(args, limit)
	return query, args
}
