package wishlistusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/wishlistusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewWishlistUsecaseMwLogger(t *testing.T) {
	u := wishlistusecase.NewWishlistUsecaseMwLogger(&mock.WishlistUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestWishlistUsecaseMwLogger_AddRemoveListStatus(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.WishlistUsecaseMock{}
	u := &wishlistusecase.WishlistUsecaseMwLogger{Next: next}

	next.AddFunc = func(ctx context.Context, req dto.AddWishlistItemRequest) (dto.WishlistItemResponse, error) {
		return dto.WishlistItemResponse{ID: 1}, nil
	}
	next.RemoveFunc = func(ctx context.Context, req dto.RemoveWishlistItemRequest) error {
		return nil
	}
	next.ListFunc = func(ctx context.Context, req dto.ListWishlistRequest) (dto.ListWishlistResponse, error) {
		return dto.ListWishlistResponse{Items: []dto.WishlistItemResponse{{ID: 1}}}, nil
	}
	next.GetStatusFunc = func(ctx context.Context, req dto.GetWishlistStatusRequest) (dto.WishlistStatusResponse, error) {
		return dto.WishlistStatusResponse{Wishlisted: true, ProductID: 5}, nil
	}

	res, err := u.Add(context.Background(), dto.AddWishlistItemRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)

	require.Nil(t, u.Remove(context.Background(), dto.RemoveWishlistItemRequest{}))

	list, err := u.List(context.Background(), dto.ListWishlistRequest{})
	require.NotEmpty(t, list)
	require.Nil(t, err)

	status, err := u.GetStatus(context.Background(), dto.GetWishlistStatusRequest{})
	require.NotEmpty(t, status)
	require.Nil(t, err)
}
