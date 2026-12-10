package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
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

func (r *CategoryRepositoryImpl) Create(ctx context.Context, db *gorm.DB, category *entity.Category) error {
	err := db.WithContext(ctx).Create(category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		return errkit.AddFuncName(err, "repository.(*CategoryRepositoryImpl).Create")
	}
	return nil
}

func (r *CategoryRepositoryImpl) Update(ctx context.Context, db *gorm.DB, category *entity.Category) error {
	err := db.WithContext(ctx).Save(category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		return errkit.AddFuncName(err, "repository.(*CategoryRepositoryImpl).Update")
	}
	return nil
}

func (r *CategoryRepositoryImpl) Delete(ctx context.Context, db *gorm.DB, category *entity.Category) error {
	err := db.WithContext(ctx).Delete(category).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CategoryRepositoryImpl).Delete")
	}
	return nil
}

func (r *CategoryRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(category).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*CategoryRepositoryImpl).FindByID")
	}
	return nil
}

func (r *CategoryRepositoryImpl) FindAll(ctx context.Context, db *gorm.DB, categoryList *entity.CategoryList) error {
	err := db.WithContext(ctx).Model(&entity.Category{}).
		Order(column.ParentID.Str()).
		Order(column.CreatedAt.Str()).
		Order(column.ID.Str()).
		Find(categoryList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*CategoryRepositoryImpl).FindAll")
	}
	return nil
}

func (r *CategoryRepositoryImpl) CountProducts(ctx context.Context, db *gorm.DB, categoryID int64) (int64, error) {
	// The reason the products table is probed before counting is because
	// that table is created by F3, so counting unconditionally would fail
	// with a missing-relation error until F3 lands.
	if !db.WithContext(ctx).Migrator().HasTable("products") {
		return 0, nil
	}

	var total int64

	err := db.WithContext(ctx).Table("products").
		Where(column.CategoryID.Eq(categoryID)).
		Count(&total).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*CategoryRepositoryImpl).CountProducts")
	}
	return total, nil
}

func (r *CategoryRepositoryImpl) CountChildren(ctx context.Context, db *gorm.DB, parentID int64) (int64, error) {
	var total int64

	err := db.WithContext(ctx).Model(&entity.Category{}).
		Where(column.ParentID.Eq(parentID)).
		Count(&total).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*CategoryRepositoryImpl).CountChildren")
	}
	return total, nil
}
