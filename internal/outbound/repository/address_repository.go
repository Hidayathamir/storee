package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryAddress.go -pkg=mock . AddressRepository

type AddressRepository interface {
	Create(ctx context.Context, db *gorm.DB, address *entity.Address) error
	Update(ctx context.Context, db *gorm.DB, address *entity.Address) error
	Delete(ctx context.Context, db *gorm.DB, address *entity.Address) error
	FindByID(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error
	FindByUserID(ctx context.Context, db *gorm.DB, addressList *entity.AddressList, userID int64) error
	ClearDefault(ctx context.Context, db *gorm.DB, userID int64) error
}

var _ AddressRepository = &AddressRepositoryImpl{}

type AddressRepositoryImpl struct {
	Cfg *config.Config
}

func NewAddressRepository(cfg *config.Config) *AddressRepositoryImpl {
	return &AddressRepositoryImpl{
		Cfg: cfg,
	}
}
