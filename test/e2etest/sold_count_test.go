package e2etest

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/stretchr/testify/require"
)

// TestSoldCount counts the units of completed orders, and search sorts by them.
func TestSoldCount(t *testing.T) {
	s := seedTwoShops(t)
	lamp, _ := s.ship(t, "")
	productID := lamp.Items[0].ProductID
	sold := func() int64 {
		return getData[dto.ProductResponse](t, "", fmt.Sprintf("/api/products/%d", productID)).SoldCount
	}
	require.Zero(t, sold(), "an order that is not completed does not count")
	for range 2 {
		requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)
	}
	require.Equal(t, int64(lamp.Items[0].Quantity), sold(), "a repeated receipt counts one time")

	waitForCondition(t, "the best seller on top", func() bool {
		found := getData[dto.SearchProductsResponse](t, "", "/api/products/_search?sort=best_selling").Items
		return len(found) > 1 && found[0].ID == productID && found[0].SoldCount == sold()
	})
}
