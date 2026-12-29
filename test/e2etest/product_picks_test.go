package e2etest

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/stretchr/testify/require"
)

func pickNames(t *testing.T, token, path string) []string {
	t.Helper()
	names := []string{}
	for _, item := range getData[dto.ProductPicksResponse](t, token, path).Items {
		names = append(names, item.Name)
	}
	return names
}

// TestProductPicks covers the recently viewed products and the recommendations.
func TestProductPicks(t *testing.T) {
	s := seedTwoShops(t)
	admin := adminToken(t)
	product := func(name string, category int64, sold int, stock int64) int64 {
		id := createdID(t, s.rival, "/api/products", dto.CreateProductRequest{Name: name, Slug: name, CategoryID: category, Status: "active"})
		addVariant(t, s.rival, id, "SKU-"+name, 1000, stock)
		require.NoError(t, db.Exec("update products set sold_count = ? where id = ?", sold, id).Error)
		return id
	}
	books := createdID(t, admin, "/api/categories", categoryRequest("Books", "books", nil))
	toys := createdID(t, admin, "/api/categories", categoryRequest("Toys", "toys", nil))
	novel := product("novel", books, 90, 5)
	atlas := product("atlas", books, 80, 5)
	product("diary", books, 70, 5)
	product("poems", books, 99, 0)
	robot := product("robot", toys, 60, 5)
	product("kite", toys, 50, 5)

	require.Equal(t, []string{"atlas", "diary"}, pickNames(t, "", fmt.Sprintf("/api/products/_recommended?product_id=%d", novel)), "a sold out product is not a pick")
	require.Equal(t, []string{"novel", "robot"}, pickNames(t, "", "/api/products/_recommended?limit=2"), "a guest gets the best of each category")

	view := func(id int64) {
		requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, fmt.Sprintf("/api/products/%d/views", id), nil)
	}
	requireStatus(t, http.StatusUnauthorized, "", http.MethodPost, fmt.Sprintf("/api/products/%d/views", novel), nil)
	requireStatus(t, http.StatusUnauthorized, "", http.MethodGet, "/api/products/_viewed", nil)
	requireStatus(t, http.StatusNotFound, s.buyer, http.MethodPost, "/api/products/999999/views", nil)
	require.Empty(t, pickNames(t, s.buyer, "/api/products/_viewed"))
	view(robot)
	view(novel)
	view(atlas)
	view(robot)
	require.Equal(t, []string{"robot", "atlas", "novel"}, pickNames(t, s.buyer, "/api/products/_viewed"), "each product one time, newest first")
	require.Empty(t, pickNames(t, s.owner, "/api/products/_viewed"))
	require.Equal(t, []string{"novel", "robot", "atlas"}, pickNames(t, s.buyer, "/api/products/_recommended?limit=3"), "books are viewed more often")
	require.NotContains(t, pickNames(t, s.rival, "/api/products/_recommended?limit=50"), "novel", "a seller does not see their own products")

	requireStatus(t, http.StatusOK, s.rival, http.MethodDelete, fmt.Sprintf("/api/products/%d", atlas), nil)
	require.Equal(t, []string{"robot", "novel"}, pickNames(t, s.buyer, "/api/products/_viewed"))
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodGet, "/api/products/_viewed?limit=51", nil)
}
