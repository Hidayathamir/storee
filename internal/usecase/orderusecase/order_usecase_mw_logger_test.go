package orderusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/orderusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewOrderUsecaseMwLogger(t *testing.T) {
	u := orderusecase.NewOrderUsecaseMwLogger(&mock.OrderUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestOrderUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.OrderUsecaseMock{}
	u := &orderusecase.OrderUsecaseMwLogger{Next: next}
	next.CreateFunc = func(ctx context.Context, req dto.CreateOrderRequest) (dto.OrderResponse, error) {
		return dto.OrderResponse{ID: 1}, nil
	}
	res, err := u.Create(context.Background(), dto.CreateOrderRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestOrderUsecaseMwLogger_GetByID(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.OrderUsecaseMock{}
	u := &orderusecase.OrderUsecaseMwLogger{Next: next}
	next.GetByIDFunc = func(ctx context.Context, req dto.GetOrderRequest) (dto.OrderResponse, error) {
		return dto.OrderResponse{ID: 1}, nil
	}
	res, err := u.GetByID(context.Background(), dto.GetOrderRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestOrderUsecaseMwLogger_List(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.OrderUsecaseMock{}
	u := &orderusecase.OrderUsecaseMwLogger{Next: next}
	next.ListFunc = func(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error) {
		return dto.ListOrdersResponse{Items: []dto.OrderResponse{{ID: 1}}}, nil
	}
	res, err := u.List(context.Background(), dto.ListOrdersRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
