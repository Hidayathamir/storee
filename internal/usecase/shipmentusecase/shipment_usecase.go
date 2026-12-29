package shipmentusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseShipment.go -pkg=mock . ShipmentUsecase

type ShipmentUsecase interface {
	Create(ctx context.Context, req dto.CreateShipmentRequest) (dto.ShipmentResponse, error)
	Complete(ctx context.Context, req dto.CompleteShipmentRequest) (dto.ShipmentResponse, error)
	GetByOrderID(ctx context.Context, req dto.GetShipmentRequest) (dto.ShipmentResponse, error)
	RequestReturn(ctx context.Context, req dto.RequestReturnRequest) (dto.ReturnResponse, error)
	DisputeReturn(ctx context.Context, req dto.DisputeReturnRequest) (dto.ReturnResponse, error)
	ApproveReturn(ctx context.Context, req dto.DecideReturnRequest) (dto.ReturnResponse, error)
	RejectReturn(ctx context.Context, req dto.DecideReturnRequest) (dto.ReturnResponse, error)
	CompleteDue(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error)
	RefundDue(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error)
	MoveParcels(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error)
	DisputeOfBannedSellers(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error)
}

var _ ShipmentUsecase = &ShipmentUsecaseImpl{}

type ShipmentUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ShipmentRepository     repository.ShipmentRepository
	OrderRepository        repository.OrderRepository
	ProductRepository      repository.ProductRepository
	OrderStatusProducer    messaging.OrderStatusProducer
	ProductChangedProducer messaging.ProductChangedProducer
}

func NewShipmentUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ShipmentRepository repository.ShipmentRepository,
	OrderRepository repository.OrderRepository,
	ProductRepository repository.ProductRepository,
	OrderStatusProducer messaging.OrderStatusProducer,
	ProductChangedProducer messaging.ProductChangedProducer,
) *ShipmentUsecaseImpl {
	return &ShipmentUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		ShipmentRepository:     ShipmentRepository,
		OrderRepository:        OrderRepository,
		ProductRepository:      ProductRepository,
		OrderStatusProducer:    OrderStatusProducer,
		ProductChangedProducer: ProductChangedProducer,
	}
}
