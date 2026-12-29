package flashsaleusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseFlashSale.go -pkg=mock . FlashSaleUsecase

type FlashSaleUsecase interface {
	Create(ctx context.Context, req dto.CreateFlashSaleRequest) (dto.FlashSaleResponse, error)
	Update(ctx context.Context, req dto.UpdateFlashSaleRequest) (dto.FlashSaleResponse, error)
	Delete(ctx context.Context, req dto.DeleteFlashSaleRequest) error
	GetByID(ctx context.Context, req dto.GetFlashSaleRequest) (dto.FlashSaleResponse, error)
	List(ctx context.Context, req dto.ListFlashSalesRequest) (dto.ListFlashSalesResponse, error)
}

var _ FlashSaleUsecase = &FlashSaleUsecaseImpl{}

type FlashSaleUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	FlashSaleRepository      repository.FlashSaleRepository
	ProductVariantRepository repository.ProductVariantRepository
	ProductRepository        repository.ProductRepository
}

func NewFlashSaleUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	FlashSaleRepository repository.FlashSaleRepository,
	ProductVariantRepository repository.ProductVariantRepository,
	ProductRepository repository.ProductRepository,
) *FlashSaleUsecaseImpl {
	return &FlashSaleUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		FlashSaleRepository:      FlashSaleRepository,
		ProductVariantRepository: ProductVariantRepository,
		ProductRepository:        ProductRepository,
	}
}
