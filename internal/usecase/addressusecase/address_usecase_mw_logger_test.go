package addressusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/addressusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewAddressUsecaseMwLogger(t *testing.T) {
	u := addressusecase.NewAddressUsecaseMwLogger(&mock.AddressUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestAddressUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.AddressUsecaseMock{}
	u := &addressusecase.AddressUsecaseMwLogger{
		Next: Next,
	}
	Next.CreateFunc = func(ctx context.Context, req dto.CreateAddressRequest) (dto.AddressResponse, error) {
		return dto.AddressResponse{ID: 1}, nil
	}
	res, err := u.Create(context.Background(), dto.CreateAddressRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestAddressUsecaseMwLogger_Update(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.AddressUsecaseMock{}
	u := &addressusecase.AddressUsecaseMwLogger{
		Next: Next,
	}
	Next.UpdateFunc = func(ctx context.Context, req dto.UpdateAddressRequest) (dto.AddressResponse, error) {
		return dto.AddressResponse{ID: 1}, nil
	}
	res, err := u.Update(context.Background(), dto.UpdateAddressRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestAddressUsecaseMwLogger_Delete(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.AddressUsecaseMock{}
	u := &addressusecase.AddressUsecaseMwLogger{
		Next: Next,
	}
	Next.DeleteFunc = func(ctx context.Context, req dto.DeleteAddressRequest) error {
		return nil
	}
	err := u.Delete(context.Background(), dto.DeleteAddressRequest{})
	require.Nil(t, err)
}

func TestAddressUsecaseMwLogger_GetByID(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.AddressUsecaseMock{}
	u := &addressusecase.AddressUsecaseMwLogger{
		Next: Next,
	}
	Next.GetByIDFunc = func(ctx context.Context, req dto.GetAddressRequest) (dto.AddressResponse, error) {
		return dto.AddressResponse{ID: 1}, nil
	}
	res, err := u.GetByID(context.Background(), dto.GetAddressRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestAddressUsecaseMwLogger_List(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.AddressUsecaseMock{}
	u := &addressusecase.AddressUsecaseMwLogger{
		Next: Next,
	}
	Next.ListFunc = func(ctx context.Context, req dto.ListAddressesRequest) ([]dto.AddressResponse, error) {
		return []dto.AddressResponse{{ID: 1}}, nil
	}
	res, err := u.List(context.Background(), dto.ListAddressesRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestAddressUsecaseMwLogger_SetDefault(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.AddressUsecaseMock{}
	u := &addressusecase.AddressUsecaseMwLogger{
		Next: Next,
	}
	Next.SetDefaultFunc = func(ctx context.Context, req dto.SetDefaultAddressRequest) (dto.AddressResponse, error) {
		return dto.AddressResponse{ID: 1, IsDefault: true}, nil
	}
	res, err := u.SetDefault(context.Background(), dto.SetDefaultAddressRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
