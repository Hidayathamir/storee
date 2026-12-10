package userusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Success_FollowerCount(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   followRepository,
	}

	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		require.Equal(t, int64(9), userID)
		// Stored follower count drifted to 1 while three follow edges exist.
		userStat.UserID = userID
		userStat.FollowerCount = 1
		return nil
	}

	followRepository.FindFollowersByFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(9), followingID)
		*followList = entity.FollowList{{ID: 1}, {ID: 2}, {ID: 3}}
		return nil
	}

	incremented := 0
	userStatRepository.IncrementFollowerCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		incremented++
		require.Equal(t, int64(9), id)
		require.Equal(t, 2, count)
		return nil
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 9, FollowerCount: 5},
		},
	})

	require.Nil(t, err)
	require.Equal(t, 1, incremented)
}

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Success_FollowingCount(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   followRepository,
	}

	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		userStat.UserID = userID
		return nil
	}

	followRepository.FindFollowingsByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(1), followerID)
		*followList = entity.FollowList{{ID: 1}, {ID: 2}}
		return nil
	}

	incremented := 0
	userStatRepository.IncrementFollowingCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		incremented++
		require.Equal(t, 2, count)
		return nil
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 1, FollowingCount: 1},
		},
	})

	require.Nil(t, err)
	require.Equal(t, 1, incremented)
}

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Success_AlreadyInSync(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   followRepository,
	}

	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		userStat.FollowerCount = 2
		return nil
	}

	followRepository.FindFollowersByFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followList *entity.FollowList, followingID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*followList = entity.FollowList{{ID: 1}, {ID: 2}}
		return nil
	}

	// Replaying an event for already-correct counts must not touch the row.
	userStatRepository.IncrementFollowerCountByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, count int) error {
		t.Fatal("stats should not be incremented when already in sync")
		return nil
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 9, FollowerCount: 1},
		},
	})

	require.Nil(t, err)
}

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Success_NoCount(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   &mock.FollowRepositoryMock{},
	}

	// No funcs on the mock: an entry without any count must not reach the DB.
	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		t.Fatal("no count to reconcile should skip the repository")
		return nil
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 9},
		},
	})

	require.Nil(t, err)
}

func TestUserUsecaseImpl_BatchUpdateUserFollowStats_Fail_FindByUserID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userStatRepository := &mock.UserStatRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:                 gormDB,
		UserStatRepository: userStatRepository,
		FollowRepository:   &mock.FollowRepositoryMock{},
	}

	userStatRepository.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, userStat *entity.UserStat, userID int64) error {
		return assert.AnError
	}

	err := u.BatchUpdateUserFollowStats(context.Background(), dto.BatchUpdateUserFollowStatsRequest{
		UserIncreaseFollowerFollowingCountList: dto.UserIncreaseFollowerFollowingCountList{
			{UserID: 9, FollowerCount: 1},
		},
	})

	require.ErrorIs(t, err, assert.AnError)
}
