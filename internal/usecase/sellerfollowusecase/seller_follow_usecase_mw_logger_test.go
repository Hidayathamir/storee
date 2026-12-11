package sellerfollowusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/sellerfollowusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewSellerFollowUsecaseMwLogger(t *testing.T) {
	u := sellerfollowusecase.NewSellerFollowUsecaseMwLogger(&mock.SellerFollowUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestSellerFollowUsecaseMwLogger_AllMethods(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.SellerFollowUsecaseMock{}
	u := &sellerfollowusecase.SellerFollowUsecaseMwLogger{Next: next}

	next.FollowFunc = func(ctx context.Context, req dto.FollowSellerRequest) (dto.SellerFollowResponse, error) {
		return dto.SellerFollowResponse{ID: 1}, nil
	}
	next.UnfollowFunc = func(ctx context.Context, req dto.UnfollowSellerRequest) error {
		return nil
	}
	next.ListFollowersFunc = func(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowersResponse, error) {
		return dto.ListSellerFollowersResponse{Items: []dto.SellerPublicUserResponse{{ID: 1}}}, nil
	}
	next.ListFollowingFunc = func(ctx context.Context, req dto.ListSellerFollowsRequest) (dto.ListSellerFollowingResponse, error) {
		return dto.ListSellerFollowingResponse{Items: []dto.SellerPublicUserResponse{{ID: 1}}}, nil
	}
	next.GetStatusFunc = func(ctx context.Context, req dto.GetSellerFollowStatusRequest) (dto.SellerFollowStatusResponse, error) {
		return dto.SellerFollowStatusResponse{Following: true}, nil
	}

	res, err := u.Follow(context.Background(), dto.FollowSellerRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)

	require.Nil(t, u.Unfollow(context.Background(), dto.UnfollowSellerRequest{}))

	followers, err := u.ListFollowers(context.Background(), dto.ListSellerFollowsRequest{})
	require.NotEmpty(t, followers)
	require.Nil(t, err)

	following, err := u.ListFollowing(context.Background(), dto.ListSellerFollowsRequest{})
	require.NotEmpty(t, following)
	require.Nil(t, err)

	status, err := u.GetStatus(context.Background(), dto.GetSellerFollowStatusRequest{})
	require.NotEmpty(t, status)
	require.Nil(t, err)
}
