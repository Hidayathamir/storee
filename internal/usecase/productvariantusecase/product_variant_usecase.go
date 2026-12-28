package productvariantusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseProductVariant.go -pkg=mock . ProductVariantUsecase

type ProductVariantUsecase interface {
	Create(ctx context.Context, req dto.CreateProductVariantRequest) (dto.ProductVariantResponse, error)
	Update(ctx context.Context, req dto.UpdateProductVariantRequest) (dto.ProductVariantResponse, error)
	Delete(ctx context.Context, req dto.DeleteProductVariantRequest) error
	ListByProduct(ctx context.Context, req dto.ListProductVariantsRequest) (dto.ListProductVariantsResponse, error)
	DecrementStock(ctx context.Context, req dto.DecrementVariantStockRequest) error
}

var _ ProductVariantUsecase = &ProductVariantUsecaseImpl{}

type ProductVariantUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ProductVariantRepository repository.ProductVariantRepository
	ProductRepository        repository.ProductRepository
	FlashSaleRepository      repository.FlashSaleRepository
	ProductChangedProducer   messaging.ProductChangedProducer
}

func NewProductVariantUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ProductVariantRepository repository.ProductVariantRepository,
	ProductRepository repository.ProductRepository,
	FlashSaleRepository repository.FlashSaleRepository,
	ProductChangedProducer messaging.ProductChangedProducer,
) *ProductVariantUsecaseImpl {
	return &ProductVariantUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		ProductVariantRepository: ProductVariantRepository,
		ProductRepository:        ProductRepository,
		FlashSaleRepository:      FlashSaleRepository,
		ProductChangedProducer:   ProductChangedProducer,
	}
}
