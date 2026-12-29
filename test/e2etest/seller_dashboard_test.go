package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
)

// TestSellerDashboard sells lamps on several days and compares the numbers with the balance.
func TestSellerDashboard(t *testing.T) {
	s := seedTwoShops(t)
	dashboard := func(token string, days int) dto.SellerDashboardResponse {
		return getData[dto.SellerDashboardResponse](t, token, fmt.Sprintf("/api/orders/_dashboard?days=%d", days))
	}
	paidAt := func(orderID int64, at time.Time) {
		require.NoError(t, db.Exec("update payments set paid_at = ? where checkout_id = (select checkout_id from orders where id = ?)", at, orderID).Error)
	}
	empty := dashboard(s.owner, 7)
	require.Zero(t, empty.Current)
	require.Len(t, empty.Daily, 7)
	require.Empty(t, empty.BestProducts)
	require.Zero(t, empty.ToDo)

	_, waiting, _ := s.checkout(t, "")
	require.Zero(t, dashboard(s.owner, 7).Current, "an unpaid order is not a sale")
	s.pay(t, waiting.ID)
	shipped, _ := s.ship(t, "")
	refunded, _ := s.ship(t, "")
	old, _ := s.ship(t, "")

	now := time.Now().In(entity.ShopTimeZone)
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, entity.ShopTimeZone)
	paidAt(waiting.ID, midnight.Add(time.Second))
	paidAt(shipped.ID, midnight.Add(-time.Second))
	paidAt(old.ID, midnight.AddDate(0, 0, -6).Add(-time.Second))

	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/return", refunded.ID), dto.RequestReturnRequest{Reason: "damaged", Detail: "broken"})
	got := dashboard(s.owner, 7)
	require.Equal(t, []int64{1, 1}, []int64{got.ToDo.ToShip, got.ToDo.Returns})
	require.Equal(t, int64(3), got.Current.Orders, "an open return is still a sale")
	requireStatus(t, http.StatusOK, s.owner, http.MethodPost, fmt.Sprintf("/api/orders/%d/return/approve", refunded.ID), nil)

	got = dashboard(s.owner, 7)
	require.Equal(t, dto.SellerSales{Orders: 2, Units: 4, Sales: 4000}, got.Current, "two lamps of 1000 per order, without shipping")
	require.Equal(t, dto.SellerSales{Orders: 1, Units: 2, Sales: 2000}, got.Previous)
	one := dto.SellerSales{Orders: 1, Units: 2, Sales: 2000}
	require.Equal(t, dto.SellerDaySales{Date: midnight.Format(time.DateOnly), SellerSales: one}, got.Daily[6])
	require.Equal(t, dto.SellerDaySales{Date: midnight.AddDate(0, 0, -1).Format(time.DateOnly), SellerSales: one}, got.Daily[5])
	require.Len(t, got.BestProducts, 1)
	require.Equal(t, "Quokka Lamp", got.BestProducts[0].ProductName)
	require.Equal(t, []int64{4, 4000}, []int64{got.BestProducts[0].Units, got.BestProducts[0].Sales})
	require.Zero(t, got.ToDo.Returns)

	month := dashboard(s.owner, 30)
	balance := balanceOf(t, s.owner)
	require.Equal(t, balance.Held+balance.Released, month.Current.Sales)
	require.Len(t, month.Daily, 30)
	rival := dashboard(s.rival, 30)
	require.Equal(t, dto.SellerSales{Orders: 4, Units: 4, Sales: 20000}, rival.Current)
	require.Equal(t, "Mug", rival.BestProducts[0].ProductName)

	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", shipped.ID), nil)
	createdID(t, s.buyer, fmt.Sprintf("/api/products/%d/reviews", got.BestProducts[0].ProductID), dto.CreateProductReviewRequest{Rating: 4})
	require.NoError(t, db.Exec("update product_variants set stock = 0 where id = ?", s.lamp).Error)
	got = dashboard(s.owner, 7)
	require.Equal(t, dto.SellerToDo{ToShip: 1, UnansweredReviews: 1, SoldOut: 1}, got.ToDo)
	require.Equal(t, int64(2), got.Current.Orders, "a completed order stays in the sales")

	requireStatus(t, http.StatusBadRequest, s.owner, http.MethodGet, "/api/orders/_dashboard?days=8", nil)
	requireStatus(t, http.StatusUnauthorized, "", http.MethodGet, "/api/orders/_dashboard", nil)
}
