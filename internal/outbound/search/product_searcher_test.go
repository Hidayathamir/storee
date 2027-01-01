package search_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/search"
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newFakeES(t *testing.T, captured *string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		switch {
		case r.Method == http.MethodHead:
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "_search"):
			body, _ := io.ReadAll(r.Body)
			*captured = string(body)
			_, _ = w.Write([]byte(`{"hits":{"total":{"value":1},"hits":[{"_id":"42"}]},"aggregations":{"categories":{"buckets":[{"key":7,"doc_count":3}]},"price_ranges":{"buckets":[{"to":100000,"doc_count":2},{"from":100000,"to":500000,"doc_count":1}]}}}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
}

func newIndexerForTest(t *testing.T, url string) search.ProductSearcher {
	t.Helper()
	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{url}})
	require.NoError(t, err)
	return search.NewProductSearcher(config.NewConfig(), client)
}

func TestProductSearcher_SearchProducts_GuestFiltersActive(t *testing.T) {
	var captured string
	server := newFakeES(t, &captured)
	defer server.Close()
	indexer := newIndexerForTest(t, server.URL)

	catID := int64(7)
	result, err := indexer.SearchProducts(context.Background(), dto.SearchProductsRequest{Query: "phone", CategoryID: &catID, Limit: 5, Offset: 10})

	require.NoError(t, err)
	assert.Equal(t, []int64{42}, result.IDs)
	assert.Equal(t, int64(1), result.Total)
	assert.Equal(t, int64(7), result.Facets.Categories[0].CategoryID)
	assert.Equal(t, int64(3), result.Facets.Categories[0].Count)
	assert.Len(t, result.Facets.PriceRanges, 2)
	assert.Contains(t, captured, `"status":"active"`)
	assert.Contains(t, captured, `"category_id":7`)
	assert.Contains(t, captured, `"query":"phone"`)
	assert.Contains(t, captured, `"from":10`)
	assert.Contains(t, captured, `"size":5`)
	assert.Contains(t, captured, `"fuzziness":"AUTO:4,8"`)
	assert.NotContains(t, captured, `.ngram`)
	assert.Contains(t, captured, `"operator":"or"`)
	assert.Contains(t, captured, `"categories"`)
	assert.Contains(t, captured, `"price_ranges"`)
}

func TestProductSearcher_SearchProducts_OwnerSkipsStatusFilter(t *testing.T) {
	var captured string
	server := newFakeES(t, &captured)
	defer server.Close()
	indexer := newIndexerForTest(t, server.URL)

	_, err := indexer.SearchProducts(context.Background(), dto.SearchProductsRequest{Query: "phone", IsOwner: true})
	require.NoError(t, err)
	assert.NotContains(t, captured, `"active"`)
}

func TestProductSearcher_SearchProducts_FiltersAndSort(t *testing.T) {
	var captured string
	server := newFakeES(t, &captured)
	defer server.Close()
	indexer := newIndexerForTest(t, server.URL)

	sellerID, minPrice, maxPrice := int64(9), int64(1000), int64(5000)
	minRating := 4.0
	_, err := indexer.SearchProducts(context.Background(), dto.SearchProductsRequest{
		Query: "phone", SellerID: &sellerID, MinPrice: &minPrice, MaxPrice: &maxPrice,
		MinRating: &minRating, InStock: true, Sort: dto.SearchProductsSortPriceAsc,
	})
	require.NoError(t, err)
	assert.Contains(t, captured, `"seller_id":9`)
	assert.Contains(t, captured, `"gte":1000`)
	assert.Contains(t, captured, `"lte":5000`)
	assert.Contains(t, captured, `"average_rating"`)
	assert.Contains(t, captured, `"in_stock":true`)
	assert.Contains(t, captured, `"price":{"missing":"_last","order":"asc"}`)
}

func TestProductSearcher_SearchProducts_PriceDescSortsDescendingFirst(t *testing.T) {
	var captured string
	server := newFakeES(t, &captured)
	defer server.Close()
	indexer := newIndexerForTest(t, server.URL)

	_, err := indexer.SearchProducts(context.Background(), dto.SearchProductsRequest{
		Query: "phone", Sort: dto.SearchProductsSortPriceDesc,
	})
	require.NoError(t, err)
	assert.Contains(t, captured, `"price":{"missing":"_last","order":"desc"}`)
	assert.NotContains(t, captured, `"order":"asc"`)
	// The reason price must lead the sort is because an in_stock pre-sort buckets out-of-stock products last, breaking price monotonicity.
	priceIdx := strings.Index(captured, `"price":{"missing"`)
	stockIdx := strings.Index(captured, `"in_stock":{"order"`)
	require.GreaterOrEqual(t, priceIdx, 0)
	require.GreaterOrEqual(t, stockIdx, 0)
	assert.Less(t, priceIdx, stockIdx, "price sort must precede in_stock sort")
}

func TestProductSearcher_SearchProducts_InjectionStaysData(t *testing.T) {
	var captured string
	server := newFakeES(t, &captured)
	defer server.Close()
	indexer := newIndexerForTest(t, server.URL)

	payload := `{"query":{"match_all":{}}}`
	_, err := indexer.SearchProducts(context.Background(), dto.SearchProductsRequest{Query: payload})
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal([]byte(captured), &decoded))
	boolQuery := decoded["query"].(map[string]any)["bool"].(map[string]any)
	must := boolQuery["must"].([]any)
	should := must[0].(map[string]any)["bool"].(map[string]any)["should"].([]any)
	multi := should[0].(map[string]any)["multi_match"].(map[string]any)
	assert.Equal(t, payload, multi["query"])
	assert.NotContains(t, multi["fields"], "description")
	description := should[1].(map[string]any)["match"].(map[string]any)["description"].(map[string]any)
	assert.Equal(t, map[string]any{"query": payload, "operator": "and"}, description)
}

func TestProductSearcher_DeleteProduct_CreatesTheIndexWithItsMappingFirst(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method)
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		if r.Method == http.MethodHead || r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	require.NoError(t, newIndexerForTest(t, server.URL).DeleteProduct(context.Background(), 7, 1))
	require.Equal(t, []string{http.MethodHead, http.MethodPut, http.MethodDelete}, requests)
}
