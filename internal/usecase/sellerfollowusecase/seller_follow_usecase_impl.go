package sellerfollowusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

// The reason Follow loads the target user before inserting is because an unknown seller must return 404 instead of a foreign-key 500.
func (u *SellerFollowUsecaseImpl) Follow(ctx context.Context, req dto.FollowSellerRequest) (dto.SellerFollowResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SellerFollowResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).Follow")
	}
	if req.FollowerID == req.FollowingID {
		err := errkit.SetMessage(errkit.SetCode(errors.New("cannot follow yourself"), http.StatusBadRequest), "cannot follow yourself")
		return dto.SellerFollowResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).Follow")
	}

	target := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &target, req.FollowingID); err != nil {
		return dto.SellerFollowResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).Follow")
	}

	follow := entity.SellerFollow{FollowerID: req.FollowerID, FollowingID: req.FollowingID}
	if err := u.SellerFollowRepository.Create(ctx, u.DB, &follow); err != nil {
		return dto.SellerFollowResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).Follow")
	}

	res := dto.SellerFollowResponse{}
	converter.EntitySellerFollowToDtoSellerFollowResponse(follow, &res)
	return res, nil
}

// The reason Unfollow treats a missing row as success is because the desired end state is already reached, so a repeated unfollow must not fail.
func (u *SellerFollowUsecaseImpl) Unfollow(ctx context.Context, req dto.UnfollowSellerRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).Unfollow")
	}

	if _, err := u.SellerFollowRepository.DeleteByFollowerIDAndFollowingID(ctx, u.DB, req.FollowerID, req.FollowingID); err != nil {
		return errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).Unfollow")
	}
	return nil
}

func (u *SellerFollowUsecaseImpl) ListFollowers(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowersResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListSellerFollowersResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).ListFollowers")
	}

	if err := u.ensureUserExists(ctx, req.UserID, "sellerfollowusecase.(*SellerFollowUsecaseImpl).ListFollowers"); err != nil {
		return dto.ListSellerFollowersResponse{}, err
	}

	followList, hasMore, nextCursor, err := u.pageFollows(ctx, req, true)
	if err != nil {
		return dto.ListSellerFollowersResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).ListFollowers")
	}

	items, err := u.hydrateUsers(ctx, followList, true, "sellerfollowusecase.(*SellerFollowUsecaseImpl).ListFollowers")
	if err != nil {
		return dto.ListSellerFollowersResponse{}, err
	}

	return dto.ListSellerFollowersResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

func (u *SellerFollowUsecaseImpl) ListFollowing(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowingResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListSellerFollowingResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).ListFollowing")
	}

	if err := u.ensureUserExists(ctx, req.UserID, "sellerfollowusecase.(*SellerFollowUsecaseImpl).ListFollowing"); err != nil {
		return dto.ListSellerFollowingResponse{}, err
	}

	followList, hasMore, nextCursor, err := u.pageFollows(ctx, req, false)
	if err != nil {
		return dto.ListSellerFollowingResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).ListFollowing")
	}

	items, err := u.hydrateUsers(ctx, followList, false, "sellerfollowusecase.(*SellerFollowUsecaseImpl).ListFollowing")
	if err != nil {
		return dto.ListSellerFollowingResponse{}, err
	}

	return dto.ListSellerFollowingResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

// The reason GetStatus treats a missing user as 404 is because the probe names a seller, so an unknown seller cannot report following=false.
func (u *SellerFollowUsecaseImpl) GetStatus(ctx context.Context, req dto.GetSellerFollowStatusRequest) (dto.SellerFollowStatusResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SellerFollowStatusResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).GetStatus")
	}

	if err := u.ensureUserExists(ctx, req.FollowingID, "sellerfollowusecase.(*SellerFollowUsecaseImpl).GetStatus"); err != nil {
		return dto.SellerFollowStatusResponse{}, err
	}

	// The reason a missing follow row reads as following=false instead of 404 is because the probe answers membership, so absence is a valid answer.
	follow := entity.SellerFollow{}
	err = u.SellerFollowRepository.FindByFollowerIDAndFollowingID(ctx, u.DB, &follow, req.FollowerID, req.FollowingID)
	if err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			return dto.SellerFollowStatusResponse{Following: false, FollowerID: req.FollowerID, FollowingID: req.FollowingID}, nil
		}
		return dto.SellerFollowStatusResponse{}, errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).GetStatus")
	}
	return dto.SellerFollowStatusResponse{Following: true, FollowerID: req.FollowerID, FollowingID: req.FollowingID}, nil
}

func (u *SellerFollowUsecaseImpl) ensureUserExists(ctx context.Context, userID int64, caller string) error {
	user := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &user, userID); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	return nil
}

func (u *SellerFollowUsecaseImpl) pageFollows(ctx context.Context, req dto.ListSellerFollowsRequest, followers bool) (entity.SellerFollowList, bool, string, error) {
	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return nil, false, "", errkit.AddFuncName(derr, "sellerfollowusecase.(*SellerFollowUsecaseImpl).pageFollows")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	followList := entity.SellerFollowList{}
	var err error
	if followers {
		err = u.SellerFollowRepository.FindPageFollowers(ctx, u.DB, &followList, req.UserID, cursor, hasCursor, limit+1)
	} else {
		err = u.SellerFollowRepository.FindPageFollowing(ctx, u.DB, &followList, req.UserID, cursor, hasCursor, limit+1)
	}
	if err != nil {
		return nil, false, "", errkit.AddFuncName(err, "sellerfollowusecase.(*SellerFollowUsecaseImpl).pageFollows")
	}

	hasMore := len(followList) > limit
	if hasMore {
		followList = followList[:limit]
	}

	nextCursor := ""
	if hasMore && len(followList) > 0 {
		last := followList[len(followList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return followList, hasMore, nextCursor, nil
}

// The reason this hydrates users by id after paging the follow rows is because cursor order must follow follow time, while the user display is live.
func (u *SellerFollowUsecaseImpl) hydrateUsers(ctx context.Context, followList entity.SellerFollowList, followers bool, caller string) ([]dto.SellerPublicUserResponse, error) {
	ids := make([]int64, 0, len(followList))
	for _, follow := range followList {
		if followers {
			ids = append(ids, follow.FollowerID)
		} else {
			ids = append(ids, follow.FollowingID)
		}
	}

	users := entity.UserList{}
	if len(ids) > 0 {
		if err := u.UserRepository.FindByIDs(ctx, u.DB, &users, ids); err != nil {
			return nil, errkit.AddFuncName(err, caller)
		}
	}
	byID := make(map[int64]entity.User, len(users))
	for _, user := range users {
		byID[user.ID] = user
	}

	items := make([]dto.SellerPublicUserResponse, 0, len(followList))
	for _, follow := range followList {
		id := follow.FollowingID
		if followers {
			id = follow.FollowerID
		}
		user, ok := byID[id]
		if !ok {
			continue
		}
		res := dto.SellerPublicUserResponse{}
		converter.EntityUserToDtoSellerPublicUserResponse(user, &res)
		items = append(items, res)
	}
	return items, nil
}
