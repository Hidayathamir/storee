package productreportusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/usecase/notificationusecase"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseProductReport.go -pkg=mock . ProductReportUsecase

// ProductReportUsecase handles the reports about products. All methods except Create are
// for admins.
type ProductReportUsecase interface {
	Create(ctx context.Context, req dto.CreateProductReportRequest) error
	List(ctx context.Context, req dto.ListProductReportsRequest) (dto.ListProductReportsResponse, error)
	Resolve(ctx context.Context, req dto.ResolveProductReportRequest) error
	RemoveProduct(ctx context.Context, req dto.RemoveProductRequest) error
	RestoreProduct(ctx context.Context, req dto.RestoreProductRequest) error
}

var _ ProductReportUsecase = &ProductReportUsecaseImpl{}

type ProductReportUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	ProductReportRepository repository.ProductReportRepository
	ProductRepository       repository.ProductRepository
	ProductChangedProducer  messaging.ProductChangedProducer
	NotificationUsecase     notificationusecase.NotificationUsecase
}

func NewProductReportUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	ProductReportRepository repository.ProductReportRepository,
	ProductRepository repository.ProductRepository,
	ProductChangedProducer messaging.ProductChangedProducer,
	NotificationUsecase notificationusecase.NotificationUsecase,
) *ProductReportUsecaseImpl {
	return &ProductReportUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		ProductReportRepository: ProductReportRepository,
		ProductRepository:       ProductRepository,
		ProductChangedProducer:  ProductChangedProducer,
		NotificationUsecase:     NotificationUsecase,
	}
}
