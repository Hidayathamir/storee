package orderusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseOrder.go -pkg=mock . OrderUsecase

type OrderUsecase interface {
	Create(ctx context.Context, req dto.CreateOrderRequest) (dto.CheckoutResponse, error)
	GetByID(ctx context.Context, req dto.GetOrderRequest) (dto.OrderResponse, error)
	List(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error)
	Cancel(ctx context.Context, req dto.CancelOrderRequest) (dto.OrderResponse, error)
	ExpirePending(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error)
	CancelUnshipped(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error)
	CancelOfBannedSellers(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error)
	SellerDashboard(ctx context.Context, req dto.GetSellerDashboardRequest) (dto.SellerDashboardResponse, error)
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
	BundleDealRepository     repository.BundleDealRepository
	PaymentRepository        repository.PaymentRepository
	OrderStatusProducer      messaging.OrderStatusProducer
	ProductChangedProducer   messaging.ProductChangedProducer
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
	BundleDealRepository repository.BundleDealRepository,
	PaymentRepository repository.PaymentRepository,
	OrderStatusProducer messaging.OrderStatusProducer,
	ProductChangedProducer messaging.ProductChangedProducer,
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
		BundleDealRepository:     BundleDealRepository,
		PaymentRepository:        PaymentRepository,
		OrderStatusProducer:      OrderStatusProducer,
		ProductChangedProducer:   ProductChangedProducer,
	}
}
