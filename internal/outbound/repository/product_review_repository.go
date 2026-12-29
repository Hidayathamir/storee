package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryProductReview.go -pkg=mock . ProductReviewRepository

type ProductReviewRepository interface {
	Create(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error
	Update(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error
	DeleteByIDAndUserID(ctx context.Context, db *gorm.DB, id int64, userID int64) error
	FindByIDAndUserID(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64, userID int64) error
	FindByProductIDAndUserID(ctx context.Context, db *gorm.DB, review *entity.ProductReview, productID int64, userID int64) error
	FindByIDForUpdate(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64) error
	SetReply(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error
	CreatePhoto(ctx context.Context, db *gorm.DB, photo *entity.ProductReviewPhoto) error
	DeletePhoto(ctx context.Context, db *gorm.DB, photo *entity.ProductReviewPhoto) error
	FindPageBySellerID(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, sellerID int64, unanswered bool, cursor pagination.Cursor, hasCursor bool, limit int) error
	CountCompletedPurchase(ctx context.Context, db *gorm.DB, productID int64, userID int64) (int64, error)
	FindPageByProductID(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, productID int64, filter entity.ProductReviewFilter, cursor pagination.Cursor, hasCursor bool, limit int) error
	AttachReviewStats(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error
	CountByRating(ctx context.Context, db *gorm.DB, counts *[]entity.ProductReviewRatingCount, productID int64) error
	FindStatsByProductID(ctx context.Context, db *gorm.DB, stats *entity.ProductReviewStats, productID int64) error
}

var _ ProductReviewRepository = &ProductReviewRepositoryImpl{}

type ProductReviewRepositoryImpl struct {
	Cfg *config.Config
}

func NewProductReviewRepository(cfg *config.Config) *ProductReviewRepositoryImpl {
	return &ProductReviewRepositoryImpl{
		Cfg: cfg,
	}
}
