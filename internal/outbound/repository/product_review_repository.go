package repository

import (
	"context"
	"errors"
	"math"
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/table"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryProductReview.go -pkg=mock . ProductReviewRepository

type ProductReviewRepository interface {
	Create(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error
	Update(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error
	DeleteByIDAndUserID(ctx context.Context, db *gorm.DB, id int64, userID int64) error
	FindByIDAndUserID(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64, userID int64) error
	CountCompletedPurchase(ctx context.Context, db *gorm.DB, productID int64, userID int64) (int64, error)
	FindPageByProductID(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, productID int64, cursor pagination.Cursor, hasCursor bool, limit int) error
	AttachReviewStats(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error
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

func (r *ProductReviewRepositoryImpl) Create(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
	err := db.WithContext(ctx).Create(review).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = errkit.SetCode(err, http.StatusConflict)
		}
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).Create")
	}
	return nil
}

func (r *ProductReviewRepositoryImpl) Update(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
	updates := map[string]any{
		column.Rating.Str():     review.Rating,
		column.ReviewText.Str(): review.ReviewText,
	}
	res := db.WithContext(ctx).Model(&entity.ProductReview{}).
		Where(column.ID.Eq(review.ID)).
		Where(column.ProductID.Eq(review.ProductID)).
		Where(column.UserID.Eq(review.UserID)).
		Updates(updates)
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*ProductReviewRepositoryImpl).Update")
	}
	if res.RowsAffected != 1 {
		err := errkit.SetCode(errors.New("product review not found"), http.StatusNotFound)
		err = errkit.SetMessage(err, "product review not found")
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).Update")
	}
	// The reason Update reloads the row is because the map update bumps updated_at in the database, so the returned struct must carry the fresh timestamp.
	reloaded := entity.ProductReview{}
	if err := r.FindByIDAndUserID(ctx, db, &reloaded, review.ID, review.UserID); err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).Update")
	}
	*review = reloaded
	return nil
}

func (r *ProductReviewRepositoryImpl) DeleteByIDAndUserID(ctx context.Context, db *gorm.DB, id int64, userID int64) error {
	res := db.WithContext(ctx).
		Where(column.ID.Eq(id)).
		Where(column.UserID.Eq(userID)).
		Delete(&entity.ProductReview{})
	if res.Error != nil {
		return errkit.AddFuncName(res.Error, "repository.(*ProductReviewRepositoryImpl).DeleteByIDAndUserID")
	}
	if res.RowsAffected != 1 {
		err := errkit.SetCode(errors.New("product review not found"), http.StatusNotFound)
		err = errkit.SetMessage(err, "product review not found")
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).DeleteByIDAndUserID")
	}
	return nil
}

func (r *ProductReviewRepositoryImpl) FindByIDAndUserID(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64, userID int64) error {
	err := db.WithContext(ctx).
		Where(column.ID.Eq(id)).
		Where(column.UserID.Eq(userID)).
		Take(review).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).FindByIDAndUserID")
	}
	return nil
}

// The reason the purchase check counts completed order items instead of trusting a client flag is because only a real completed order proves the buyer received the product.
func (r *ProductReviewRepositoryImpl) CountCompletedPurchase(ctx context.Context, db *gorm.DB, productID int64, userID int64) (int64, error) {
	var count int64
	orderSubquery := db.Model(&entity.Order{}).
		Select(column.ID.Str()).
		Where(column.UserID.Eq(userID)).
		Where(column.Status.Eq(entity.OrderStatusCompleted))
	q, arg := column.OrderID.InSubquery(orderSubquery)
	pq, parg := column.ProductID.Eq(productID)
	err := db.WithContext(ctx).Model(&entity.OrderItem{}).
		Where(q, arg).
		Where(pq, parg).
		Count(&count).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).CountCompletedPurchase")
	}
	return count, nil
}

func (r *ProductReviewRepositoryImpl) FindPageByProductID(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, productID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).Table(table.ProductReview).
		Where(column.ProductID.Eq(productID)).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	err := query.Find(reviewList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).FindPageByProductID")
	}
	return nil
}

// The reason AttachReviewStats runs one grouped query for the whole page is because the list endpoint must stay one extra round-trip however long the page is.
// The reason the average is rounded to two decimals at the repository edge is because the raw AVG double would otherwise leak float noise into every product response.
func roundAverageRating(v float64) float64 {
	return math.Round(v*100) / 100
}

func (r *ProductReviewRepositoryImpl) AttachReviewStats(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
	if len(*productList) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(*productList))
	for _, p := range *productList {
		ids = append(ids, p.ID)
	}
	rows := []entity.ProductReviewStats{}
	q, arg := column.ProductID.In(ids)
	err := db.WithContext(ctx).Model(&entity.ProductReview{}).
		Select(column.ProductID.Str()+", COALESCE(AVG("+column.Rating.Str()+"), 0) AS "+column.AverageRating.Str()+", COUNT(*) AS "+column.ReviewCount.Str()).
		Where(q, arg).
		Group(column.ProductID.Str()).
		Scan(&rows).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).AttachReviewStats")
	}
	byProduct := make(map[int64]*entity.ProductReviewStats, len(rows))
	for i := range rows {
		row := rows[i]
		row.AverageRating = roundAverageRating(row.AverageRating)
		byProduct[row.ProductID] = &row
	}
	for i := range *productList {
		if stats, ok := byProduct[(*productList)[i].ID]; ok {
			(*productList)[i].ReviewStats = stats
		}
	}
	return nil
}

func (r *ProductReviewRepositoryImpl) FindStatsByProductID(ctx context.Context, db *gorm.DB, stats *entity.ProductReviewStats, productID int64) error {
	stats.ProductID = productID
	q, arg := column.ProductID.Eq(productID)
	err := db.WithContext(ctx).Model(&entity.ProductReview{}).
		Select(column.ProductID.Str()+", COALESCE(AVG("+column.Rating.Str()+"), 0) AS "+column.AverageRating.Str()+", COUNT(*) AS "+column.ReviewCount.Str()).
		Where(q, arg).
		Group(column.ProductID.Str()).
		Take(stats).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			stats.AverageRating = 0
			stats.ReviewCount = 0
			return nil
		}
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).FindStatsByProductID")
	}
	stats.AverageRating = roundAverageRating(stats.AverageRating)
	return nil
}
