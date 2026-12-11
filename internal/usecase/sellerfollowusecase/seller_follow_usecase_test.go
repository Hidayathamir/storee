package sellerfollowusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSellerFollowUsecaseImpl_Follow_Success(t *testing.T) {
	f := newSellerFollowUsecase(t)
	f.Follow.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow) error {
		follow.ID = 42
		require.Equal(t, int64(1), follow.FollowerID)
		require.Equal(t, int64(9), follow.FollowingID)
		return nil
	}

	res, err := f.Usecase.Follow(context.Background(), dto.FollowSellerRequest{FollowerID: 1, FollowingID: 9})
	require.NoError(t, err)
	require.Equal(t, int64(42), res.ID)
	require.Equal(t, int64(9), res.FollowingID)
}

func TestSellerFollowUsecaseImpl_Follow_Fail_SelfFollow(t *testing.T) {
	f := newSellerFollowUsecase(t)

	_, err := f.Usecase.Follow(context.Background(), dto.FollowSellerRequest{FollowerID: 1, FollowingID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestSellerFollowUsecaseImpl_Follow_Fail_UnknownSeller(t *testing.T) {
	f := newSellerFollowUsecase(t)
	f.User.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "sellerfollowusecase_test.TestSellerFollowUsecaseImpl_Follow_Fail_UnknownSeller")
	}

	_, err := f.Usecase.Follow(context.Background(), dto.FollowSellerRequest{FollowerID: 1, FollowingID: 999})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestSellerFollowUsecaseImpl_Unfollow_Idempotent(t *testing.T) {
	f := newSellerFollowUsecase(t)
	f.Follow.DeleteByFollowerIDAndFollowingIDFunc = func(ctx context.Context, db *gorm.DB, followerID int64, followingID int64) (int64, error) {
		require.Equal(t, int64(1), followerID)
		require.Equal(t, int64(9), followingID)
		return 0, nil
	}

	err := f.Usecase.Unfollow(context.Background(), dto.UnfollowSellerRequest{FollowerID: 1, FollowingID: 9})
	require.NoError(t, err)
}

func TestSellerFollowUsecaseImpl_ListFollowers_Success_Pagination(t *testing.T) {
	f := newSellerFollowUsecase(t)
	now := time.Now()
	f.Follow.FindPageFollowersFunc = func(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followingID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, 3, limit)
		*followList = entity.SellerFollowList{
			{ID: 3, FollowerID: 30, FollowingID: followingID, CreatedAt: now},
			{ID: 2, FollowerID: 20, FollowingID: followingID, CreatedAt: now},
			{ID: 1, FollowerID: 10, FollowingID: followingID, CreatedAt: now},
		}
		return nil
	}
	f.User.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.Equal(t, []int64{30, 20}, ids)
		*userList = entity.UserList{
			{ID: 10, Username: "ten"},
			{ID: 30, Username: "thirty"},
		}
		return nil
	}

	res, err := f.Usecase.ListFollowers(context.Background(), dto.ListSellerFollowsRequest{UserID: 9, Limit: 2})
	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Equal(t, "thirty", res.Items[0].Username)
	require.True(t, res.HasMore)
	require.NotEmpty(t, res.NextCursor)
	decoded, ok, derr := pagination.Decode(res.NextCursor)
	require.NoError(t, derr)
	require.True(t, ok)
	require.Equal(t, int64(2), decoded.ID)
}

func TestSellerFollowUsecaseImpl_ListFollowing_Success(t *testing.T) {
	f := newSellerFollowUsecase(t)

	res, err := f.Usecase.ListFollowing(context.Background(), dto.ListSellerFollowsRequest{UserID: 1})
	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Equal(t, int64(9), res.Items[0].ID)
}

func TestSellerFollowUsecaseImpl_ListFollowers_Fail_UnknownUser(t *testing.T) {
	f := newSellerFollowUsecase(t)
	f.User.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "sellerfollowusecase_test.TestSellerFollowUsecaseImpl_ListFollowers_Fail_UnknownUser")
	}

	_, err := f.Usecase.ListFollowers(context.Background(), dto.ListSellerFollowsRequest{UserID: 999})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestSellerFollowUsecaseImpl_GetStatus_TrueAndFalse(t *testing.T) {
	f := newSellerFollowUsecase(t)
	f.Follow.FindByFollowerIDAndFollowingIDFunc = func(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow, followerID int64, followingID int64) error {
		follow.ID = 7
		follow.FollowerID = followerID
		follow.FollowingID = followingID
		return nil
	}

	res, err := f.Usecase.GetStatus(context.Background(), dto.GetSellerFollowStatusRequest{FollowerID: 1, FollowingID: 9})
	require.NoError(t, err)
	require.True(t, res.Following)

	f.Follow.FindByFollowerIDAndFollowingIDFunc = func(ctx context.Context, db *gorm.DB, follow *entity.SellerFollow, followerID int64, followingID int64) error {
		err := errkit.SetCode(errors.New("seller follow not found"), http.StatusNotFound)
		return errkit.AddFuncName(err, "sellerfollowusecase_test.TestSellerFollowUsecaseImpl_GetStatus_TrueAndFalse")
	}

	res, err = f.Usecase.GetStatus(context.Background(), dto.GetSellerFollowStatusRequest{FollowerID: 1, FollowingID: 9})
	require.NoError(t, err)
	require.False(t, res.Following)
}

func TestSellerFollowUsecaseImpl_GetStatus_Fail_UnknownSeller(t *testing.T) {
	f := newSellerFollowUsecase(t)
	f.User.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "sellerfollowusecase_test.TestSellerFollowUsecaseImpl_GetStatus_Fail_UnknownSeller")
	}

	_, err := f.Usecase.GetStatus(context.Background(), dto.GetSellerFollowStatusRequest{FollowerID: 1, FollowingID: 999})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}
