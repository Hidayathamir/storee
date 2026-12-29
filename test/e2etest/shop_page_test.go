package e2etest

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/stretchr/testify/require"
)

// TestShopPage shows the numbers of a shop to a guest.
func TestShopPage(t *testing.T) {
	s := seedTwoShops(t)
	ownerID := userIDOf(t, s.owner)
	path := fmt.Sprintf("/api/users/%d/shop", ownerID)
	var productID int64
	require.NoError(t, db.Raw("select id from products where slug = 'quokka-lamp'").Scan(&productID).Error)
	createdID(t, s.owner, "/api/products", dto.CreateProductRequest{Name: "Draft", Slug: "draft", CategoryID: categoryOf(t, productID)})

	shop := getData[dto.ShopResponse](t, "", path)
	require.Equal(t, defaultUsername, shop.Username)
	require.NotNil(t, shop.JoinedAt)
	require.Equal(t, []int64{1, 0, 0}, []int64{shop.ProductCount, shop.FollowerCount, shop.ReviewCount}, "the draft does not count")

	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/users/%d/follow", ownerID), nil)
	lamp, _ := s.ship(t, "")
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/orders/%d/complete", lamp.ID), nil)
	createdID(t, s.buyer, fmt.Sprintf("/api/products/%d/reviews", productID), dto.CreateProductReviewRequest{Rating: 4, ReviewText: "good"})
	shop = getData[dto.ShopResponse](t, "", path)
	require.Equal(t, []int64{1, 1, 1}, []int64{shop.ProductCount, shop.FollowerCount, shop.ReviewCount})
	require.InDelta(t, 4, shop.AverageRating, 0.001)

	requireStatus(t, http.StatusOK, adminToken(t), http.MethodPut, fmt.Sprintf("/api/users/%d/ban", ownerID), dto.BanUserRequest{Reason: "fakes"})
	shop = getData[dto.ShopResponse](t, "", path)
	require.True(t, shop.Banned)
	require.Zero(t, shop.FollowerCount)
	requireStatus(t, http.StatusNotFound, "", http.MethodGet, "/api/users/999999/shop", nil)
}
