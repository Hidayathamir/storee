package paymentusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecasePayment.go -pkg=mock . PaymentUsecase

type PaymentUsecase interface {
	Pay(ctx context.Context, req dto.CreatePaymentRequest) (dto.PaymentResponse, error)
	Confirm(ctx context.Context, req dto.ConfirmPaymentRequest) (dto.PaymentResponse, error)
}

var _ PaymentUsecase = &PaymentUsecaseImpl{}

type PaymentUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	PaymentRepository     repository.PaymentRepository
	OrderRepository       repository.OrderRepository
	IdempotencyRepository repository.IdempotencyRepository
	OrderStatusProducer   messaging.OrderStatusProducer
}

func NewPaymentUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	PaymentRepository repository.PaymentRepository,
	OrderRepository repository.OrderRepository,
	IdempotencyRepository repository.IdempotencyRepository,
	OrderStatusProducer messaging.OrderStatusProducer,
) *PaymentUsecaseImpl {
	return &PaymentUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		PaymentRepository:     PaymentRepository,
		OrderRepository:       OrderRepository,
		IdempotencyRepository: IdempotencyRepository,
		OrderStatusProducer:   OrderStatusProducer,
	}
}
