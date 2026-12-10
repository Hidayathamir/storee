package categoryusecase

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseCategory.go -pkg=mock . CategoryUsecase

type CategoryUsecase interface {
	Create(ctx context.Context, req dto.CreateCategoryRequest) (dto.CategoryResponse, error)
	Update(ctx context.Context, req dto.UpdateCategoryRequest) (dto.CategoryResponse, error)
	Delete(ctx context.Context, req dto.DeleteCategoryRequest) error
	GetByID(ctx context.Context, req dto.GetCategoryRequest) (dto.CategoryResponse, error)
	Tree(ctx context.Context) ([]dto.CategoryResponse, error)
}

var _ CategoryUsecase = &CategoryUsecaseImpl{}

type CategoryUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	CategoryRepository repository.CategoryRepository
}

func NewCategoryUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	CategoryRepository repository.CategoryRepository,
) *CategoryUsecaseImpl {
	return &CategoryUsecaseImpl{
		Config: Cfg,
		DB:     DB,

		CategoryRepository: CategoryRepository,
	}
}
