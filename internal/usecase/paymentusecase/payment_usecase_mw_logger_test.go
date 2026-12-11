package paymentusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/paymentusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewPaymentUsecaseMwLogger(t *testing.T) {
	u := paymentusecase.NewPaymentUsecaseMwLogger(&mock.PaymentUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestPaymentUsecaseMwLogger_Pay(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.PaymentUsecaseMock{}
	u := &paymentusecase.PaymentUsecaseMwLogger{Next: next}
	next.PayFunc = func(ctx context.Context, req dto.CreatePaymentRequest) (dto.PaymentResponse, error) {
		return dto.PaymentResponse{ID: 1}, nil
	}
	res, err := u.Pay(context.Background(), dto.CreatePaymentRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestPaymentUsecaseMwLogger_Confirm(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.PaymentUsecaseMock{}
	u := &paymentusecase.PaymentUsecaseMwLogger{Next: next}
	next.ConfirmFunc = func(ctx context.Context, req dto.ConfirmPaymentRequest) (dto.PaymentResponse, error) {
		return dto.PaymentResponse{ID: 1}, nil
	}
	res, err := u.Confirm(context.Background(), dto.ConfirmPaymentRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
