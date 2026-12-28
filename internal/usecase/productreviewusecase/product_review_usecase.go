package productreviewusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseProductReview.go -pkg=mock . ProductReviewUsecase

type ProductReviewUsecase interface {
	Create(ctx context.Context, req dto.CreateProductReviewRequest) (dto.ProductReviewResponse, error)
	Update(ctx context.Context, req dto.UpdateProductReviewRequest) (dto.ProductReviewResponse, error)
	Delete(ctx context.Context, req dto.DeleteProductReviewRequest) error
	ListByProduct(ctx context.Context, req dto.ListProductReviewsRequest) (dto.ListProductReviewsResponse, error)
	GetSummary(ctx context.Context, req dto.GetProductReviewSummaryRequest) (dto.ProductReviewSummaryResponse, error)
}

var _ ProductReviewUsecase = &ProductReviewUsecaseImpl{}

type ProductReviewUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ProductReviewRepository repository.ProductReviewRepository
	ProductRepository       repository.ProductRepository
	ProductChangedProducer  messaging.ProductChangedProducer
}

func NewProductReviewUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ProductReviewRepository repository.ProductReviewRepository,
	ProductRepository repository.ProductRepository,
	ProductChangedProducer messaging.ProductChangedProducer,
) *ProductReviewUsecaseImpl {
	return &ProductReviewUsecaseImpl{
		Config:                  Cfg,
		DB:                      DB,
		ProductReviewRepository: ProductReviewRepository,
		ProductRepository:       ProductRepository,
		ProductChangedProducer:  ProductChangedProducer,
	}
}
