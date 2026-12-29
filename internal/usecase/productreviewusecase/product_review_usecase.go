package productreviewusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"github.com/Hidayathamir/storee/internal/usecase/notificationusecase"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseProductReview.go -pkg=mock . ProductReviewUsecase

type ProductReviewUsecase interface {
	Create(ctx context.Context, req dto.CreateProductReviewRequest) (dto.ProductReviewResponse, error)
	Update(ctx context.Context, req dto.UpdateProductReviewRequest) (dto.ProductReviewResponse, error)
	Delete(ctx context.Context, req dto.DeleteProductReviewRequest) error
	ListByProduct(ctx context.Context, req dto.ListProductReviewsRequest) (dto.ListProductReviewsResponse, error)
	AddPhoto(ctx context.Context, req dto.AddReviewPhotoRequest) (dto.ProductReviewResponse, error)
	DeletePhoto(ctx context.Context, req dto.DeleteReviewPhotoRequest) (dto.ProductReviewResponse, error)
	Reply(ctx context.Context, req dto.ReplyToReviewRequest) (dto.ProductReviewResponse, error)
	GetMine(ctx context.Context, req dto.GetMyReviewRequest) (dto.MyReviewResponse, error)
	ListBySeller(ctx context.Context, req dto.ListSellerReviewsRequest) (dto.ListProductReviewsResponse, error)
	GetSummary(ctx context.Context, req dto.GetProductReviewSummaryRequest) (dto.ProductReviewSummaryResponse, error)
}

var _ ProductReviewUsecase = &ProductReviewUsecaseImpl{}

type ProductReviewUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ProductReviewRepository repository.ProductReviewRepository
	ProductRepository       repository.ProductRepository
	UserRepository          repository.UserRepository
	ReviewStorage           storage.ReviewStorage
	ProductChangedProducer  messaging.ProductChangedProducer
	NotificationUsecase     notificationusecase.NotificationUsecase
}

func NewProductReviewUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ProductReviewRepository repository.ProductReviewRepository,
	ProductRepository repository.ProductRepository,
	UserRepository repository.UserRepository,
	ReviewStorage storage.ReviewStorage,
	ProductChangedProducer messaging.ProductChangedProducer,
	NotificationUsecase notificationusecase.NotificationUsecase,
) *ProductReviewUsecaseImpl {
	return &ProductReviewUsecaseImpl{
		Config:                  Cfg,
		DB:                      DB,
		ProductReviewRepository: ProductReviewRepository,
		ProductRepository:       ProductRepository,
		UserRepository:          UserRepository,
		ReviewStorage:           ReviewStorage,
		ProductChangedProducer:  ProductChangedProducer,
		NotificationUsecase:     NotificationUsecase,
	}
}
