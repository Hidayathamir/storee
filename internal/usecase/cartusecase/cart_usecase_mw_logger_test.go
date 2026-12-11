package cartusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/cartusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewCartUsecaseMwLogger(t *testing.T) {
	u := cartusecase.NewCartUsecaseMwLogger(&mock.CartUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestCartUsecaseMwLogger_AddItem(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.CartUsecaseMock{}
	u := &cartusecase.CartUsecaseMwLogger{Next: next}
	next.AddItemFunc = func(ctx context.Context, req dto.AddCartItemRequest) (dto.CartItemResponse, error) {
		return dto.CartItemResponse{ID: 1}, nil
	}
	res, err := u.AddItem(context.Background(), dto.AddCartItemRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestCartUsecaseMwLogger_UpdateItem(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.CartUsecaseMock{}
	u := &cartusecase.CartUsecaseMwLogger{Next: next}
	next.UpdateItemFunc = func(ctx context.Context, req dto.UpdateCartItemRequest) (dto.CartItemResponse, error) {
		return dto.CartItemResponse{ID: 1}, nil
	}
	res, err := u.UpdateItem(context.Background(), dto.UpdateCartItemRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestCartUsecaseMwLogger_DeleteItem(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.CartUsecaseMock{}
	u := &cartusecase.CartUsecaseMwLogger{Next: next}
	next.DeleteItemFunc = func(ctx context.Context, req dto.DeleteCartItemRequest) error {
		return nil
	}
	err := u.DeleteItem(context.Background(), dto.DeleteCartItemRequest{})
	require.Nil(t, err)
}

func TestCartUsecaseMwLogger_GetCart(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.CartUsecaseMock{}
	u := &cartusecase.CartUsecaseMwLogger{Next: next}
	next.GetCartFunc = func(ctx context.Context, req dto.GetCartRequest) (dto.CartResponse, error) {
		return dto.CartResponse{ID: 1}, nil
	}
	res, err := u.GetCart(context.Background(), dto.GetCartRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestCartUsecaseMwLogger_Preview(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.CartUsecaseMock{}
	u := &cartusecase.CartUsecaseMwLogger{Next: next}
	next.PreviewFunc = func(ctx context.Context, req dto.CartPreviewRequest) (dto.CartPreviewResponse, error) {
		return dto.CartPreviewResponse{Subtotal: 100, Total: 90}, nil
	}
	res, err := u.Preview(context.Background(), dto.CartPreviewRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
