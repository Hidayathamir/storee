package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryCategory.go -pkg=mock . CategoryRepository

type CategoryRepository interface {
	Create(ctx context.Context, db *gorm.DB, category *entity.Category) error
	Update(ctx context.Context, db *gorm.DB, category *entity.Category) error
	Delete(ctx context.Context, db *gorm.DB, category *entity.Category) error
	FindByID(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error
	FindAll(ctx context.Context, db *gorm.DB, categoryList *entity.CategoryList) error
	CountChildren(ctx context.Context, db *gorm.DB, parentID int64) (int64, error)
	CountProducts(ctx context.Context, db *gorm.DB, categoryID int64) (int64, error)
}

var _ CategoryRepository = &CategoryRepositoryImpl{}

type CategoryRepositoryImpl struct {
	Cfg *config.Config
}

func NewCategoryRepository(cfg *config.Config) *CategoryRepositoryImpl {
	return &CategoryRepositoryImpl{
		Cfg: cfg,
	}
}
