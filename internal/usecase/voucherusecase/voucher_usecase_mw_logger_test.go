package voucherusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/voucherusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewVoucherUsecaseMwLogger(t *testing.T) {
	u := voucherusecase.NewVoucherUsecaseMwLogger(&mock.VoucherUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestVoucherUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.VoucherUsecaseMock{}
	u := &voucherusecase.VoucherUsecaseMwLogger{Next: next}
	next.CreateFunc = func(ctx context.Context, req dto.CreateVoucherRequest) (dto.VoucherResponse, error) {
		return dto.VoucherResponse{ID: 1}, nil
	}
	res, err := u.Create(context.Background(), dto.CreateVoucherRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestVoucherUsecaseMwLogger_Update(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.VoucherUsecaseMock{}
	u := &voucherusecase.VoucherUsecaseMwLogger{Next: next}
	next.UpdateFunc = func(ctx context.Context, req dto.UpdateVoucherRequest) (dto.VoucherResponse, error) {
		return dto.VoucherResponse{ID: 1}, nil
	}
	res, err := u.Update(context.Background(), dto.UpdateVoucherRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestVoucherUsecaseMwLogger_Delete(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.VoucherUsecaseMock{}
	u := &voucherusecase.VoucherUsecaseMwLogger{Next: next}
	next.DeleteFunc = func(ctx context.Context, req dto.DeleteVoucherRequest) error { return nil }
	err := u.Delete(context.Background(), dto.DeleteVoucherRequest{})
	require.Nil(t, err)
}

func TestVoucherUsecaseMwLogger_GetByID(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.VoucherUsecaseMock{}
	u := &voucherusecase.VoucherUsecaseMwLogger{Next: next}
	next.GetByIDFunc = func(ctx context.Context, req dto.GetVoucherRequest) (dto.VoucherResponse, error) {
		return dto.VoucherResponse{ID: 1}, nil
	}
	res, err := u.GetByID(context.Background(), dto.GetVoucherRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestVoucherUsecaseMwLogger_List(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.VoucherUsecaseMock{}
	u := &voucherusecase.VoucherUsecaseMwLogger{Next: next}
	next.ListFunc = func(ctx context.Context, req dto.ListVouchersRequest) (dto.ListVouchersResponse, error) {
		return dto.ListVouchersResponse{Items: []dto.VoucherResponse{{ID: 1}}}, nil
	}
	res, err := u.List(context.Background(), dto.ListVouchersRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
