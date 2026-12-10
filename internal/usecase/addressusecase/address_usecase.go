package addressusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseAddress.go -pkg=mock . AddressUsecase

type AddressUsecase interface {
	Create(ctx context.Context, req dto.CreateAddressRequest) (dto.AddressResponse, error)
	Update(ctx context.Context, req dto.UpdateAddressRequest) (dto.AddressResponse, error)
	Delete(ctx context.Context, req dto.DeleteAddressRequest) error
	GetByID(ctx context.Context, req dto.GetAddressRequest) (dto.AddressResponse, error)
	List(ctx context.Context, req dto.ListAddressesRequest) ([]dto.AddressResponse, error)
	SetDefault(ctx context.Context, req dto.SetDefaultAddressRequest) (dto.AddressResponse, error)
}

var _ AddressUsecase = &AddressUsecaseImpl{}

type AddressUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	AddressRepository repository.AddressRepository
}

func NewAddressUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	AddressRepository repository.AddressRepository,
) *AddressUsecaseImpl {
	return &AddressUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		AddressRepository: AddressRepository,
	}
}
