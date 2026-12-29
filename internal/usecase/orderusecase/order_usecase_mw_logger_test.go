package orderusecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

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
	next.CreateFunc = func(ctx context.Context, req dto.CreateOrderRequest) (dto.CheckoutResponse, error) {
		return dto.CheckoutResponse{ID: 1}, nil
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

func TestOrderUsecaseMwLogger_CancelExpirePending(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.OrderUsecaseMock{}
	u := &orderusecase.OrderUsecaseMwLogger{Next: next}
	next.CancelFunc = func(ctx context.Context, req dto.CancelOrderRequest) (dto.OrderResponse, error) {
		return dto.OrderResponse{ID: 1, Status: "cancelled"}, nil
	}
	next.ExpirePendingFunc = func(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
		return 3, 2, []int64{7}, nil
	}
	res, err := u.Cancel(context.Background(), dto.CancelOrderRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
	scanned, cancelled, failedIDs, err := u.ExpirePending(context.Background(), time.Now(), 100, nil)
	require.Equal(t, 3, scanned)
	require.Equal(t, 2, cancelled)
	require.Equal(t, []int64{7}, failedIDs)
	require.Nil(t, err)

	next.SellerDashboardFunc = func(context.Context, dto.GetSellerDashboardRequest) (dto.SellerDashboardResponse, error) {
		return dto.SellerDashboardResponse{Days: 7}, errors.New("boom")
	}
	dashboard, err := u.SellerDashboard(context.Background(), dto.GetSellerDashboardRequest{})
	require.Equal(t, 7, dashboard.Days)
	require.EqualError(t, err, "boom")
}
