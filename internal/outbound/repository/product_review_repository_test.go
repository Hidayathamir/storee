package repository_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newReviewRepoDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)

	return gormDB, mockDB
}

func TestProductReviewRepository_CountCompletedPurchase(t *testing.T) {
	db, mockDB := newReviewRepoDB(t)
	repo := repository.NewProductReviewRepository(config.NewConfig())

	rows := sqlmock.NewRows([]string{"count"}).AddRow(int64(2))
	mockDB.ExpectQuery(`SELECT count\(\*\) FROM "order_items" WHERE order_id IN \(SELECT "id" FROM "orders" WHERE user_id = \$1 AND status = \$2\) AND product_id = \$3`).
		WithArgs(int64(7), entity.OrderStatusCompleted, int64(5)).
		WillReturnRows(rows)

	count, err := repo.CountCompletedPurchase(context.Background(), db, 5, 7)

	require.NoError(t, err)
	require.Equal(t, int64(2), count)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestProductReviewRepository_AttachReviewStats_RoundsAverage(t *testing.T) {
	db, mockDB := newReviewRepoDB(t)
	repo := repository.NewProductReviewRepository(config.NewConfig())

	rows := sqlmock.NewRows([]string{"product_id", "average_rating", "review_count"}).
		AddRow(int64(5), 4.333333333333333, int64(3))
	mockDB.ExpectQuery(`SELECT product_id, COALESCE\(AVG\(rating\), 0\) AS average_rating, COUNT\(\*\) AS review_count FROM "product_reviews" WHERE product_id IN \(\$1,\$2\) GROUP BY "product_id"`).WithArgs(int64(5), int64(9)).
		WillReturnRows(rows)

	productList := entity.ProductList{{ID: 5}, {ID: 9}}
	err := repo.AttachReviewStats(context.Background(), db, &productList)

	require.NoError(t, err)
	require.NotNil(t, productList[0].ReviewStats)
	require.InDelta(t, 4.33, productList[0].ReviewStats.AverageRating, 0.001)
	require.Equal(t, int64(3), productList[0].ReviewStats.ReviewCount)
	require.Nil(t, productList[1].ReviewStats)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestProductReviewRepository_FindStatsByProductID_EmptyIsZero(t *testing.T) {
	db, mockDB := newReviewRepoDB(t)
	repo := repository.NewProductReviewRepository(config.NewConfig())

	mockDB.ExpectQuery(`SELECT product_id, COALESCE\(AVG\(rating\), 0\) AS average_rating, COUNT\(\*\) AS review_count FROM "product_reviews" WHERE product_id = \$1 GROUP BY "product_id" LIMIT \$2`).
		WithArgs(int64(5), 1).
		WillReturnRows(sqlmock.NewRows([]string{"product_id", "average_rating", "review_count"}))

	stats := entity.ProductReviewStats{}
	err := repo.FindStatsByProductID(context.Background(), db, &stats, 5)

	require.NoError(t, err)
	require.Equal(t, int64(5), stats.ProductID)
	require.Equal(t, float64(0), stats.AverageRating)
	require.Equal(t, int64(0), stats.ReviewCount)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestProductReviewRepository_FindStatsByProductID_RoundsAverage(t *testing.T) {
	db, mockDB := newReviewRepoDB(t)
	repo := repository.NewProductReviewRepository(config.NewConfig())

	rows := sqlmock.NewRows([]string{"product_id", "average_rating", "review_count"}).
		AddRow(int64(5), 4.666666666666667, int64(3))
	mockDB.ExpectQuery(`SELECT product_id, COALESCE\(AVG\(rating\), 0\) AS average_rating, COUNT\(\*\) AS review_count FROM "product_reviews" WHERE product_id = \$1 GROUP BY "product_id" LIMIT \$2`).
		WithArgs(int64(5), 1).
		WillReturnRows(rows)

	stats := entity.ProductReviewStats{}
	err := repo.FindStatsByProductID(context.Background(), db, &stats, 5)

	require.NoError(t, err)
	require.InDelta(t, 4.67, stats.AverageRating, 0.001)
	require.Equal(t, int64(3), stats.ReviewCount)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestProductReviewRepository_Update_ReloadsUpdatedAt(t *testing.T) {
	db, mockDB := newReviewRepoDB(t)
	repo := repository.NewProductReviewRepository(config.NewConfig())

	createdAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "product_reviews" SET "rating"=\$1,"review_text"=\$2,"updated_at"=\$3 WHERE id = \$4 AND product_id = \$5 AND user_id = \$6`).
		WithArgs(2, "changed", sqlmock.AnyArg(), int64(42), int64(5), int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()
	rows := sqlmock.NewRows([]string{"id", "product_id", "user_id", "rating", "review_text", "created_at", "updated_at"}).
		AddRow(int64(42), int64(5), int64(7), 2, "changed", createdAt, updatedAt)
	mockDB.ExpectQuery(`SELECT \* FROM "product_reviews" WHERE id = \$1 AND user_id = \$2 LIMIT \$3`).
		WithArgs(int64(42), int64(7), 1).
		WillReturnRows(rows)

	review := entity.ProductReview{ID: 42, ProductID: 5, UserID: 7, Rating: 2, ReviewText: "changed"}
	mockDB.ExpectQuery(`SELECT \* FROM "product_review_photos"`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	err := repo.Update(context.Background(), db, &review)

	require.NoError(t, err)
	require.True(t, review.UpdatedAt.Equal(updatedAt))
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestProductReviewRepository_Update_NoRowsIsNotFound(t *testing.T) {
	db, mockDB := newReviewRepoDB(t)
	repo := repository.NewProductReviewRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "product_reviews" SET "rating"=\$1,"review_text"=\$2,"updated_at"=\$3 WHERE id = \$4 AND product_id = \$5 AND user_id = \$6`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mockDB.ExpectCommit()

	review := entity.ProductReview{ID: 42, ProductID: 5, UserID: 7, Rating: 2}
	err := repo.Update(context.Background(), db, &review)

	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, mockDB.ExpectationsWereMet())
}
