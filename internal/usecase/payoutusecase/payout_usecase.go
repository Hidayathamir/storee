package payoutusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecasePayout.go -pkg=mock . PayoutUsecase

type PayoutUsecase interface {
	Balance(ctx context.Context, sellerID int64) (dto.SellerBalanceResponse, error)
	Create(ctx context.Context, req dto.CreatePayoutRequest) (dto.PayoutResponse, error)
	List(ctx context.Context, req dto.ListPayoutsRequest) (dto.ListPayoutsResponse, error)
}

var _ PayoutUsecase = &PayoutUsecaseImpl{}

type PayoutUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	PayoutRepository repository.PayoutRepository
	OrderRepository  repository.OrderRepository
	UserRepository   repository.UserRepository
}

func NewPayoutUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	PayoutRepository repository.PayoutRepository,
	OrderRepository repository.OrderRepository,
	UserRepository repository.UserRepository,
) *PayoutUsecaseImpl {
	return &PayoutUsecaseImpl{
		Config:           Cfg,
		DB:               DB,
		PayoutRepository: PayoutRepository,
		OrderRepository:  OrderRepository,
		UserRepository:   UserRepository,
	}
}
