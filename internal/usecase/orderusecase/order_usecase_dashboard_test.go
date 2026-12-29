package orderusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestOrderUsecaseImpl_SellerDashboard(t *testing.T) {
	now := time.Now().In(entity.ShopTimeZone)
	day := func(ago int) string { return now.AddDate(0, 0, -ago).Format(time.DateOnly) }
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, entity.ShopTimeZone)
	f := newOrderUsecase(t)
	f.Order.FindSellerDaysFunc = func(_ context.Context, _ *gorm.DB, days *[]entity.SellerDay, sellerID int64, since time.Time) error {
		require.Equal(t, int64(7), sellerID)
		require.True(t, since.Equal(midnight.AddDate(0, 0, -13)), since)
		*days = []entity.SellerDay{
			{Day: day(13), Orders: 1, Units: 1, Sales: 100},
			{Day: day(7), Orders: 1, Units: 2, Sales: 200},
			{Day: day(6), Orders: 2, Units: 3, Sales: 1000},
			{Day: day(0), Orders: 1, Units: 4, Sales: 5000},
		}
		return nil
	}
	f.Order.FindSellerBestProductsFunc = func(_ context.Context, _ *gorm.DB, products *[]entity.SellerBestProduct, sellerID int64, since time.Time, limit int) error {
		require.Equal(t, []int64{7, 5}, []int64{sellerID, int64(limit)})
		require.True(t, since.Equal(midnight.AddDate(0, 0, -6)), since)
		*products = []entity.SellerBestProduct{{ProductID: 5, ProductName: "Lamp", Units: 7, Sales: 6500}}
		return nil
	}
	f.Order.FindSellerToDoFunc = func(_ context.Context, _ *gorm.DB, toDo *entity.SellerToDo, sellerID int64) error {
		require.Equal(t, int64(7), sellerID)
		*toDo = entity.SellerToDo{ToShip: 1, Returns: 2, UnansweredReviews: 3, SoldOut: 4}
		return nil
	}

	res, err := f.Usecase.SellerDashboard(context.Background(), dto.GetSellerDashboardRequest{SellerID: 7, Days: 7})
	require.NoError(t, err)
	require.Equal(t, dto.SellerSales{Orders: 3, Units: 7, Sales: 6000}, res.Current)
	require.Equal(t, dto.SellerSales{Orders: 2, Units: 3, Sales: 300}, res.Previous)
	require.Equal(t, dto.SellerToDo{ToShip: 1, Returns: 2, UnansweredReviews: 3, SoldOut: 4}, res.ToDo)
	require.Equal(t, []dto.SellerBestProduct{{ProductID: 5, ProductName: "Lamp", Units: 7, Sales: 6500}}, res.BestProducts)
	require.Len(t, res.Daily, 7)
	require.Equal(t, dto.SellerDaySales{Date: day(6), SellerSales: dto.SellerSales{Orders: 2, Units: 3, Sales: 1000}}, res.Daily[0])
	require.Equal(t, dto.SellerDaySales{Date: day(5)}, res.Daily[1])
	require.Equal(t, dto.SellerDaySales{Date: day(0), SellerSales: dto.SellerSales{Orders: 1, Units: 4, Sales: 5000}}, res.Daily[6])

	_, err = f.Usecase.SellerDashboard(context.Background(), dto.GetSellerDashboardRequest{SellerID: 7, Days: 8})
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	f.Order.FindSellerToDoFunc = func(context.Context, *gorm.DB, *entity.SellerToDo, int64) error { return errors.New("boom") }
	_, err = f.Usecase.SellerDashboard(context.Background(), dto.GetSellerDashboardRequest{SellerID: 7, Days: 7})
	require.ErrorContains(t, err, "boom")
}
