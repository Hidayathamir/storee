package repository

import (
	"context"
	"errors"
	"math"
	"net/http"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"gorm.io/gorm"
)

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
		Preload("Photos", inIDOrder).
		Take(review).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).FindByIDAndUserID")
	}
	return nil
}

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

func (r *ProductReviewRepositoryImpl) FindPageByProductID(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, productID int64, filter entity.ProductReviewFilter, cursor pagination.Cursor, hasCursor bool, limit int) error {
	query := db.WithContext(ctx).
		Where(column.ProductID.Eq(productID)).
		Preload("Photos", inIDOrder).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if filter.Rating > 0 {
		query = query.Where(column.Rating.Eq(filter.Rating))
	}
	if filter.WithPhotos {
		query = query.Where(column.ID.InSubquery(db.Model(&entity.ProductReviewPhoto{}).Select(column.ReviewID.Str())))
	}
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

// CountByRating counts the reviews of a product per number of stars.
func (r *ProductReviewRepositoryImpl) CountByRating(ctx context.Context, db *gorm.DB, counts *[]entity.ProductReviewRatingCount, productID int64) error {
	withPhotos := db.Model(&entity.ProductReviewPhoto{}).Select(column.ReviewID.Str())
	err := db.WithContext(ctx).Model(&entity.ProductReview{}).
		Select(column.Rating.Str()+", COUNT(*) AS "+column.ReviewCount.Str()+", COUNT(*) FILTER (WHERE "+column.ID.Str()+" IN (?)) AS "+column.PhotoReviewCount.Str(), withPhotos).
		Where(column.ProductID.Eq(productID)).
		Group(column.Rating.Str()).
		Find(counts).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).CountByRating")
	}
	return nil
}

func inIDOrder(db *gorm.DB) *gorm.DB {
	return db.Order(column.ID.Str())
}

// FindPageBySellerID returns the reviews of all products of the seller, newest first.
func (r *ProductReviewRepositoryImpl) FindPageBySellerID(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, sellerID int64, unanswered bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
	products := db.Model(&entity.Product{}).Select(column.ID.Str()).Where(column.SellerID.Eq(sellerID))
	query := db.WithContext(ctx).
		Where(column.ProductID.InSubquery(products)).
		Preload("Photos", inIDOrder).
		Order(column.CreatedAt.Desc()).
		Order(column.ID.Desc()).
		Limit(limit)
	if unanswered {
		query = query.Where(column.SellerReply.Eq(""))
	}
	if hasCursor {
		q, cAt, cID := column.KeysetBefore(cursor.CreatedAt, cursor.ID)
		query = query.Where(q, cAt, cID)
	}
	if err := query.Find(reviewList).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).FindPageBySellerID")
	}
	return nil
}

// FindByIDForUpdate locks the review until the end of the transaction.
func (r *ProductReviewRepositoryImpl) FindByIDForUpdate(ctx context.Context, db *gorm.DB, review *entity.ProductReview, id int64) error {
	err := db.WithContext(ctx).Clauses(lockForUpdate()).
		Where(column.ID.Eq(id)).
		Preload("Photos", inIDOrder).
		Take(review).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusNotFound), "product review not found")
		}
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).FindByIDForUpdate")
	}
	return nil
}

// SetReply stores the reply of the seller. It does not change the time of the review.
func (r *ProductReviewRepositoryImpl) SetReply(ctx context.Context, db *gorm.DB, review *entity.ProductReview) error {
	err := db.WithContext(ctx).Model(&entity.ProductReview{}).
		Where(column.ID.Eq(review.ID)).
		UpdateColumns(map[string]any{
			column.SellerReply.Str():     review.SellerReply,
			column.SellerRepliedAt.Str(): review.SellerRepliedAt,
		}).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).SetReply")
	}
	return nil
}

func (r *ProductReviewRepositoryImpl) CreatePhoto(ctx context.Context, db *gorm.DB, photo *entity.ProductReviewPhoto) error {
	if err := db.WithContext(ctx).Create(photo).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).CreatePhoto")
	}
	return nil
}

func (r *ProductReviewRepositoryImpl) DeletePhoto(ctx context.Context, db *gorm.DB, photo *entity.ProductReviewPhoto) error {
	if err := db.WithContext(ctx).Where(column.ID.Eq(photo.ID)).Delete(&entity.ProductReviewPhoto{}).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).DeletePhoto")
	}
	return nil
}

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

// FindByProductIDAndUserID finds the only review that a user can have for a product.
// Without one, review.ID stays 0.
func (r *ProductReviewRepositoryImpl) FindByProductIDAndUserID(ctx context.Context, db *gorm.DB, review *entity.ProductReview, productID int64, userID int64) error {
	err := db.WithContext(ctx).
		Where(column.ProductID.Eq(productID)).
		Where(column.UserID.Eq(userID)).
		Preload("Photos", inIDOrder).
		Limit(1).
		Find(review).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ProductReviewRepositoryImpl).FindByProductIDAndUserID")
	}
	return nil
}
