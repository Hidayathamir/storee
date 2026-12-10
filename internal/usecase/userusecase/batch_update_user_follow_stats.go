package userusecase

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *UserUsecaseImpl) BatchUpdateUserFollowStats(ctx context.Context, req dto.BatchUpdateUserFollowStatsRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).BatchUpdateUserFollowStats")
	}

	for _, v := range req.UserIncreaseFollowerFollowingCountList {
		err = u.reconcileFollowStats(ctx, v)
		if err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithField("v", v).Warn()
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).BatchUpdateUserFollowStats")
		}
	}

	return nil
}

// reconcileFollowStats sets user_stats to the number of active follow rows
// instead of applying the event's delta verbatim: a duplicated, replayed or
// lost event then cannot drift the counters away from the follows table.
func (u *UserUsecaseImpl) reconcileFollowStats(ctx context.Context, v dto.UserIncreaseFollowerFollowingCount) error {
	if !v.HasFollowerCount() && !v.HasFollowingCount() {
		logkit.Logger.WithContext(ctx).WithField("v", v).Warn("no follower count or following count to reconcile")
		return nil
	}

	userStat := entity.UserStat{}
	err := u.UserStatRepository.FindByUserID(ctx, u.DB, &userStat, v.UserID)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).reconcileFollowStats")
	}

	var followerDelta, followingDelta int

	if v.HasFollowerCount() {
		followerList := entity.FollowList{}
		// A negative limit means no limit; the row count itself is the truth.
		err = u.FollowRepository.FindFollowersByFollowingID(ctx, u.DB, &followerList, v.UserID, time.Time{}, 0, -1)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).reconcileFollowStats")
		}
		followerDelta = len(followerList) - userStat.FollowerCount
	}

	if v.HasFollowingCount() {
		followingList := entity.FollowList{}
		err = u.FollowRepository.FindFollowingsByFollowerID(ctx, u.DB, &followingList, v.UserID, time.Time{}, 0, -1)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).reconcileFollowStats")
		}
		followingDelta = len(followingList) - userStat.FollowingCount
	}

	switch {
	case followerDelta != 0 && followingDelta != 0:
		err = u.UserStatRepository.IncrementFollowerCountAndFollowingCountByID(ctx, u.DB, v.UserID, followerDelta, followingDelta)
	case followerDelta != 0:
		err = u.UserStatRepository.IncrementFollowerCountByID(ctx, u.DB, v.UserID, followerDelta)
	case followingDelta != 0:
		err = u.UserStatRepository.IncrementFollowingCountByID(ctx, u.DB, v.UserID, followingDelta)
	default:
		return nil
	}
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).reconcileFollowStats")
	}

	return nil
}
