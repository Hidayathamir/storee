package productusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseProduct.go -pkg=mock . ProductUsecase

type ProductUsecase interface {
	Create(ctx context.Context, req dto.CreateProductRequest) (dto.ProductResponse, error)
	Update(ctx context.Context, req dto.UpdateProductRequest) (dto.ProductResponse, error)
	Delete(ctx context.Context, req dto.DeleteProductRequest) error
	GetByID(ctx context.Context, req dto.GetProductRequest) (dto.ProductResponse, error)
	List(ctx context.Context, req dto.ListProductsRequest) (dto.ListProductsResponse, error)
	UploadImage(ctx context.Context, req dto.UploadProductImageRequest) (dto.ProductResponse, error)
	DeleteImage(ctx context.Context, req dto.DeleteProductImageRequest) (dto.ProductResponse, error)
}

var _ ProductUsecase = &ProductUsecaseImpl{}

type ProductUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ProductRepository        repository.ProductRepository
	CategoryRepository       repository.CategoryRepository
	ProductVariantRepository repository.ProductVariantRepository
	ProductReviewRepository  repository.ProductReviewRepository
	FlashSaleRepository      repository.FlashSaleRepository
	ProductStorage           storage.ProductStorage
	ProductChangedProducer   messaging.ProductChangedProducer
}

func NewProductUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ProductRepository repository.ProductRepository,
	CategoryRepository repository.CategoryRepository,
	ProductVariantRepository repository.ProductVariantRepository,
	ProductReviewRepository repository.ProductReviewRepository,
	FlashSaleRepository repository.FlashSaleRepository,
	ProductStorage storage.ProductStorage,
	ProductChangedProducer messaging.ProductChangedProducer,
) *ProductUsecaseImpl {
	return &ProductUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		ProductRepository:        ProductRepository,
		CategoryRepository:       CategoryRepository,
		ProductVariantRepository: ProductVariantRepository,
		ProductReviewRepository:  ProductReviewRepository,
		FlashSaleRepository:      FlashSaleRepository,
		ProductStorage:           ProductStorage,
		ProductChangedProducer:   ProductChangedProducer,
	}
}
