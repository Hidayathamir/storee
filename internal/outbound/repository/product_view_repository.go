package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryProductView.go -pkg=mock . ProductViewRepository

// ProductViewRepository keeps the newest products that a user opened, and picks products
// from them. FindViewedIDs lists them newest first. FindSimilarIDs returns best sellers
// of the same category. FindSuggestedIDs mixes the best sellers of all categories; a
// category that the user viewed, saved or bought more often gets more places.
type ProductViewRepository interface {
	Save(ctx context.Context, db *gorm.DB, userID int64, productID int64) error
	FindViewedIDs(ctx context.Context, db *gorm.DB, ids *[]int64, userID int64, limit int) error
	FindSimilarIDs(ctx context.Context, db *gorm.DB, ids *[]int64, productID int64, limit int) error
	FindSuggestedIDs(ctx context.Context, db *gorm.DB, ids *[]int64, userID int64, limit int) error
}

var _ ProductViewRepository = &ProductViewRepositoryImpl{}

type ProductViewRepositoryImpl struct {
	Cfg *config.Config
}

func NewProductViewRepository(cfg *config.Config) *ProductViewRepositoryImpl {
	return &ProductViewRepositoryImpl{
		Cfg: cfg,
	}
}
