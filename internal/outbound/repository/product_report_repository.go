package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryProductReport.go -pkg=mock . ProductReportRepository

type ProductReportRepository interface {
	Create(ctx context.Context, db *gorm.DB, report *entity.ProductReport) error
	FindPage(ctx context.Context, db *gorm.DB, reportList *entity.ProductReportList, resolved bool, beforeID int64, limit int) error
	Resolve(ctx context.Context, db *gorm.DB, id int64, adminID int64) error
	ResolveOfProduct(ctx context.Context, db *gorm.DB, productID int64, adminID int64) error
}

var _ ProductReportRepository = &ProductReportRepositoryImpl{}

type ProductReportRepositoryImpl struct {
	Cfg *config.Config
}

func NewProductReportRepository(cfg *config.Config) *ProductReportRepositoryImpl {
	return &ProductReportRepositoryImpl{
		Cfg: cfg,
	}
}
