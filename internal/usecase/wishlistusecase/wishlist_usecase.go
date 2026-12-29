package wishlistusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseWishlist.go -pkg=mock . WishlistUsecase

type WishlistUsecase interface {
	Add(ctx context.Context, req dto.AddWishlistItemRequest) (dto.WishlistItemResponse, error)
	Remove(ctx context.Context, req dto.RemoveWishlistItemRequest) error
	List(ctx context.Context, req dto.ListWishlistRequest) (dto.ListWishlistResponse, error)
	GetStatus(ctx context.Context, req dto.GetWishlistStatusRequest) (dto.WishlistStatusResponse, error)
}

var _ WishlistUsecase = &WishlistUsecaseImpl{}

type WishlistUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	WishlistRepository  repository.WishlistRepository
	ProductRepository   repository.ProductRepository
	FlashSaleRepository repository.FlashSaleRepository
}

func NewWishlistUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	WishlistRepository repository.WishlistRepository,
	ProductRepository repository.ProductRepository,
	FlashSaleRepository repository.FlashSaleRepository,
) *WishlistUsecaseImpl {
	return &WishlistUsecaseImpl{
		Config:              Cfg,
		DB:                  DB,
		WishlistRepository:  WishlistRepository,
		ProductRepository:   ProductRepository,
		FlashSaleRepository: FlashSaleRepository,
	}
}
