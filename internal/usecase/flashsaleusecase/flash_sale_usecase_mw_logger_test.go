package flashsaleusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/flashsaleusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewFlashSaleUsecaseMwLogger(t *testing.T) {
	u := flashsaleusecase.NewFlashSaleUsecaseMwLogger(&mock.FlashSaleUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestFlashSaleUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.FlashSaleUsecaseMock{}
	u := &flashsaleusecase.FlashSaleUsecaseMwLogger{Next: next}
	next.CreateFunc = func(ctx context.Context, req dto.CreateFlashSaleRequest) (dto.FlashSaleResponse, error) {
		return dto.FlashSaleResponse{ID: 1}, nil
	}
	res, err := u.Create(context.Background(), dto.CreateFlashSaleRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestFlashSaleUsecaseMwLogger_Update(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.FlashSaleUsecaseMock{}
	u := &flashsaleusecase.FlashSaleUsecaseMwLogger{Next: next}
	next.UpdateFunc = func(ctx context.Context, req dto.UpdateFlashSaleRequest) (dto.FlashSaleResponse, error) {
		return dto.FlashSaleResponse{ID: 1}, nil
	}
	res, err := u.Update(context.Background(), dto.UpdateFlashSaleRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestFlashSaleUsecaseMwLogger_Delete(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.FlashSaleUsecaseMock{}
	u := &flashsaleusecase.FlashSaleUsecaseMwLogger{Next: next}
	next.DeleteFunc = func(ctx context.Context, req dto.DeleteFlashSaleRequest) error { return nil }
	err := u.Delete(context.Background(), dto.DeleteFlashSaleRequest{})
	require.Nil(t, err)
}

func TestFlashSaleUsecaseMwLogger_GetByID(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.FlashSaleUsecaseMock{}
	u := &flashsaleusecase.FlashSaleUsecaseMwLogger{Next: next}
	next.GetByIDFunc = func(ctx context.Context, req dto.GetFlashSaleRequest) (dto.FlashSaleResponse, error) {
		return dto.FlashSaleResponse{ID: 1}, nil
	}
	res, err := u.GetByID(context.Background(), dto.GetFlashSaleRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestFlashSaleUsecaseMwLogger_List(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.FlashSaleUsecaseMock{}
	u := &flashsaleusecase.FlashSaleUsecaseMwLogger{Next: next}
	next.ListFunc = func(ctx context.Context, req dto.ListFlashSalesRequest) (dto.ListFlashSalesResponse, error) {
		return dto.ListFlashSalesResponse{Items: []dto.FlashSaleResponse{{ID: 1}}}, nil
	}
	res, err := u.List(context.Background(), dto.ListFlashSalesRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
