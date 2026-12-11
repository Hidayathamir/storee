package shipmentusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/shipmentusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewShipmentUsecaseMwLogger(t *testing.T) {
	u := shipmentusecase.NewShipmentUsecaseMwLogger(&mock.ShipmentUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestShipmentUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ShipmentUsecaseMock{}
	u := &shipmentusecase.ShipmentUsecaseMwLogger{Next: next}
	next.CreateFunc = func(ctx context.Context, req dto.CreateShipmentRequest) (dto.ShipmentResponse, error) {
		return dto.ShipmentResponse{ID: 1}, nil
	}
	res, err := u.Create(context.Background(), dto.CreateShipmentRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestShipmentUsecaseMwLogger_Complete(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ShipmentUsecaseMock{}
	u := &shipmentusecase.ShipmentUsecaseMwLogger{Next: next}
	next.CompleteFunc = func(ctx context.Context, req dto.CompleteShipmentRequest) (dto.ShipmentResponse, error) {
		return dto.ShipmentResponse{ID: 1}, nil
	}
	res, err := u.Complete(context.Background(), dto.CompleteShipmentRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestShipmentUsecaseMwLogger_GetByOrderID(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.ShipmentUsecaseMock{}
	u := &shipmentusecase.ShipmentUsecaseMwLogger{Next: next}
	next.GetByOrderIDFunc = func(ctx context.Context, req dto.GetShipmentRequest) (dto.ShipmentResponse, error) {
		return dto.ShipmentResponse{ID: 1}, nil
	}
	res, err := u.GetByOrderID(context.Background(), dto.GetShipmentRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
