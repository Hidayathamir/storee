package voucherusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseVoucher.go -pkg=mock . VoucherUsecase

type VoucherUsecase interface {
	Create(ctx context.Context, req dto.CreateVoucherRequest) (dto.VoucherResponse, error)
	Update(ctx context.Context, req dto.UpdateVoucherRequest) (dto.VoucherResponse, error)
	Delete(ctx context.Context, req dto.DeleteVoucherRequest) error
	GetByID(ctx context.Context, req dto.GetVoucherRequest) (dto.VoucherResponse, error)
	List(ctx context.Context, req dto.ListVouchersRequest) (dto.ListVouchersResponse, error)
	ListOfShop(ctx context.Context, req dto.ListShopVouchersRequest) (dto.ListVouchersResponse, error)
}

var _ VoucherUsecase = &VoucherUsecaseImpl{}

type VoucherUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	VoucherRepository repository.VoucherRepository
}

func NewVoucherUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	VoucherRepository repository.VoucherRepository,
) *VoucherUsecaseImpl {
	return &VoucherUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		VoucherRepository: VoucherRepository,
	}
}
