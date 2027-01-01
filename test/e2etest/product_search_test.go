package e2etest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/require"
)

func doSearchRequest(t *testing.T, token, path string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e2eBaseURL()+path, nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", bearerToken(token))
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, data
}

func searchProducts(t *testing.T, token, query string) dto.SearchProductsResponse {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	var last dto.SearchProductsResponse
	for {
		status, data := doSearchRequest(t, token, "/api/products/_search"+query)
		require.Equal(t, http.StatusOK, status, string(data))
		body := &response.WebResponse[dto.SearchProductsResponse]{}
		require.NoError(t, json.Unmarshal(data, body))
		last = body.Data
		if time.Now().After(deadline) {
			return last
		}
		// The reason search polls instead of asserting once is because indexing is refresh=true but the check tolerates slow first-index creation on a cold cluster.
		if len(last.Items) > 0 {
			return last
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func TestProductSearchFlow(t *testing.T) {
	ClearAll()
	ClearSearchIndex(t)

	token := registerAndLoginDefaultUser(t)

	status, data := doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Phones", "phones-search", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	categoryBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, categoryBody))
	categoryID := categoryBody.Data.ID
	require.NotZero(t, categoryID)

	// Draft stays hidden from guests.
	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Zebra Phone Draft", Slug: "zebra-phone-draft", Description: "draft zebra phone", CategoryID: categoryID,
	})
	require.Equal(t, http.StatusOK, status, string(data))
	draft := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, draft))
	draftID := draft.Data.ID

	WaitForAsyncEventsToDrain()
	guestDraft := searchProducts(t, "", "?q=zebra")
	require.NotContains(t, searchIDs(guestDraft.Items), draftID)
	ownerDraft := searchProducts(t, token, fmt.Sprintf("?q=zebra&seller_id=%d", GetFirstUser(t).ID))
	require.Contains(t, searchIDs(ownerDraft.Items), draftID)

	// Activate and search by name/description/category.
	status, data = doProductRequest(t, token, http.MethodPut, fmt.Sprintf("/api/products/%d", draftID), dto.UpdateProductRequest{
		Name: "Zebra Phone Draft", Slug: "zebra-phone-draft", Description: "draft zebra phone with a cepat charger", CategoryID: categoryID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))

	WaitForAsyncEventsToDrain()
	guestActive := searchProducts(t, "", "?q=zebra&category_id="+fmt.Sprint(categoryID))
	require.Contains(t, searchIDs(guestActive.Items), draftID)
	require.GreaterOrEqual(t, guestActive.Total, int64(1))

	// A typing error in the name still finds the product, and a word that only looks like a word of the description does not.
	require.Contains(t, searchIDs(searchProducts(t, "", "?q=zebta").Items), draftID)
	require.Contains(t, searchIDs(searchProducts(t, "", "?q=cepat+charger").Items), draftID)
	require.Empty(t, searchProducts(t, "", "?q=sepatu").Items)
	require.Empty(t, searchProducts(t, "", "?q=cepet").Items)

	// Reindex rebuilds from the database (covers pre-existing rows).
	status, data = doProductRequest(t, adminToken(t), http.MethodPost, "/api/products/_reindex", nil)
	require.Equal(t, http.StatusOK, status, string(data))
	reindexed := &response.WebResponse[dto.ReindexProductsResponse]{}
	require.NoError(t, json.Unmarshal(data, reindexed))
	require.GreaterOrEqual(t, reindexed.Data.Indexed, int64(1))

	// Non-matching query returns empty.
	status, data = doSearchRequest(t, "", "/api/products/_search?q=zzzznotfound")
	require.Equal(t, http.StatusOK, status, string(data))
	empty := &response.WebResponse[dto.SearchProductsResponse]{}
	require.NoError(t, json.Unmarshal(data, empty))
	require.Empty(t, empty.Data.Items)

	// Delete removes it from search (poll until gone).
	status, data = doProductRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/products/%d", draftID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	WaitForAsyncEventsToDrain()
	require.NotContains(t, searchIDs(searchProducts(t, "", "?q=zebra").Items), draftID)
}

func searchIDs(items []dto.ProductResponse) []int64 {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

func containsID(ids []int64, want int64) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

func ClearSearchIndex(t *testing.T) {
	t.Helper()
	for _, index := range []string{"products", "products-v2"} {
		req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:19200/"+index+"/_delete_by_query?refresh=true&conflicts=proceed", strings.NewReader(`{"query":{"match_all":{}}}`))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Contains(t, []int{http.StatusOK, http.StatusNotFound}, res.StatusCode, "cannot clear index %s", index)
	}
}
