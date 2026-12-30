package cartusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseCart.go -pkg=mock . CartUsecase

type CartUsecase interface {
	AddItem(ctx context.Context, req dto.AddCartItemRequest) (dto.CartItemResponse, error)
	UpdateItem(ctx context.Context, req dto.UpdateCartItemRequest) (dto.CartItemResponse, error)
	DeleteItem(ctx context.Context, req dto.DeleteCartItemRequest) error
	GetCart(ctx context.Context, req dto.GetCartRequest) (dto.CartResponse, error)
	Preview(ctx context.Context, req dto.CartPreviewRequest) (dto.CartPreviewResponse, error)
	ListVouchers(ctx context.Context, req dto.ListCartVouchersRequest) (dto.ListCartVouchersResponse, error)
}

var _ CartUsecase = &CartUsecaseImpl{}

type CartUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	CartRepository           repository.CartRepository
	ProductVariantRepository repository.ProductVariantRepository
	FlashSaleRepository      repository.FlashSaleRepository
	BundleDealRepository     repository.BundleDealRepository
	VoucherRepository        repository.VoucherRepository
	AddressRepository        repository.AddressRepository
}

func NewCartUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	CartRepository repository.CartRepository,
	ProductVariantRepository repository.ProductVariantRepository,
	FlashSaleRepository repository.FlashSaleRepository,
	BundleDealRepository repository.BundleDealRepository,
	VoucherRepository repository.VoucherRepository,
	AddressRepository repository.AddressRepository,
) *CartUsecaseImpl {
	return &CartUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		CartRepository:           CartRepository,
		ProductVariantRepository: ProductVariantRepository,
		FlashSaleRepository:      FlashSaleRepository,
		BundleDealRepository:     BundleDealRepository,
		VoucherRepository:        VoucherRepository,
		AddressRepository:        AddressRepository,
	}
}
