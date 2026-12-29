package productsearchusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/search"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseProductSearch.go -pkg=mock . ProductSearchUsecase

type ProductSearchUsecase interface {
	Search(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResponse, error)
	SyncProduct(ctx context.Context, event dto.ProductChangedEvent) error
	Reindex(ctx context.Context) (dto.ReindexProductsResponse, error)
	RecordView(ctx context.Context, req dto.ViewProductRequest) error
	ListViewed(ctx context.Context, req dto.ListViewedProductsRequest) (dto.ProductPicksResponse, error)
	Recommend(ctx context.Context, req dto.RecommendProductsRequest) (dto.ProductPicksResponse, error)
}

var _ ProductSearchUsecase = &ProductSearchUsecaseImpl{}

type ProductSearchUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ProductRepository       repository.ProductRepository
	ProductReviewRepository repository.ProductReviewRepository
	ProductViewRepository   repository.ProductViewRepository
	FlashSaleRepository     repository.FlashSaleRepository
	ProductSearcher         search.ProductSearcher
}

func NewProductSearchUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ProductRepository repository.ProductRepository,
	ProductReviewRepository repository.ProductReviewRepository,
	ProductViewRepository repository.ProductViewRepository,
	FlashSaleRepository repository.FlashSaleRepository,
	ProductSearcher search.ProductSearcher,
) *ProductSearchUsecaseImpl {
	return &ProductSearchUsecaseImpl{
		Config:                  Cfg,
		DB:                      DB,
		ProductRepository:       ProductRepository,
		ProductReviewRepository: ProductReviewRepository,
		ProductViewRepository:   ProductViewRepository,
		FlashSaleRepository:     FlashSaleRepository,
		ProductSearcher:         ProductSearcher,
	}
}
