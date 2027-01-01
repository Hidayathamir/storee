package bundledealusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseBundleDeal.go -pkg=mock . BundleDealUsecase

// BundleDealUsecase handles the bundle deals of a shop.
type BundleDealUsecase interface {
	Create(ctx context.Context, req dto.CreateBundleDealRequest) error
	Update(ctx context.Context, req dto.UpdateBundleDealRequest) error
	Delete(ctx context.Context, req dto.DeleteBundleDealRequest) error
	ListOwn(ctx context.Context, req dto.ListBundleDealsRequest) (dto.ListBundleDealsResponse, error)
	ListOfProduct(ctx context.Context, req dto.ListProductBundleDealsRequest) (dto.ListBundleDealsResponse, error)
}

var _ BundleDealUsecase = &BundleDealUsecaseImpl{}

type BundleDealUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	BundleDealRepository repository.BundleDealRepository
	ProductRepository    repository.ProductRepository
	FlashSaleRepository  repository.FlashSaleRepository
}

func NewBundleDealUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	BundleDealRepository repository.BundleDealRepository,
	ProductRepository repository.ProductRepository,
	FlashSaleRepository repository.FlashSaleRepository,
) *BundleDealUsecaseImpl {
	return &BundleDealUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		BundleDealRepository: BundleDealRepository,
		ProductRepository:    ProductRepository,
		FlashSaleRepository:  FlashSaleRepository,
	}
}
