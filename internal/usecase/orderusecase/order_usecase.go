package orderusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseOrder.go -pkg=mock . OrderUsecase

type OrderUsecase interface {
	Create(ctx context.Context, req dto.CreateOrderRequest) (dto.OrderResponse, error)
	GetByID(ctx context.Context, req dto.GetOrderRequest) (dto.OrderResponse, error)
	List(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error)
}

var _ OrderUsecase = &OrderUsecaseImpl{}

type OrderUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	OrderRepository          repository.OrderRepository
	CartRepository           repository.CartRepository
	AddressRepository        repository.AddressRepository
	ProductVariantRepository repository.ProductVariantRepository
	ProductRepository        repository.ProductRepository
	VoucherRepository        repository.VoucherRepository
	FlashSaleRepository      repository.FlashSaleRepository
}

func NewOrderUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	OrderRepository repository.OrderRepository,
	CartRepository repository.CartRepository,
	AddressRepository repository.AddressRepository,
	ProductVariantRepository repository.ProductVariantRepository,
	ProductRepository repository.ProductRepository,
	VoucherRepository repository.VoucherRepository,
	FlashSaleRepository repository.FlashSaleRepository,
) *OrderUsecaseImpl {
	return &OrderUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		OrderRepository:          OrderRepository,
		CartRepository:           CartRepository,
		AddressRepository:        AddressRepository,
		ProductVariantRepository: ProductVariantRepository,
		ProductRepository:        ProductRepository,
		VoucherRepository:        VoucherRepository,
		FlashSaleRepository:      FlashSaleRepository,
	}
}
