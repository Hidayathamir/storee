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

// The reason these tests run against a fake Elasticsearch server is because
// they must prove the wire query filters drafts for guests and keeps user
// text as data, without a live cluster.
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
			_, _ = w.Write([]byte(`{"hits":{"total":{"value":1},"hits":[{"_id":"42"}]}}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
}

func newIndexerForTest(t *testing.T, url string) search.ProductIndexer {
	t.Helper()
	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{url}})
	require.NoError(t, err)
	return search.NewProductIndexer(config.NewConfig(), client)
}

func TestProductIndexer_SearchProducts_GuestFiltersActive(t *testing.T) {
	var captured string
	server := newFakeES(t, &captured)
	defer server.Close()
	indexer := newIndexerForTest(t, server.URL)

	catID := int64(7)
	ids, total, err := indexer.SearchProducts(context.Background(), dto.SearchProductsRequest{Query: "phone", CategoryID: &catID, Limit: 5, Offset: 10})

	require.NoError(t, err)
	assert.Equal(t, []int64{42}, ids)
	assert.Equal(t, int64(1), total)
	assert.Contains(t, captured, `"status":"active"`)
	assert.Contains(t, captured, `"category_id":7`)
	assert.Contains(t, captured, `"query":"phone"`)
	assert.Contains(t, captured, `"from":10`)
	assert.Contains(t, captured, `"size":5`)
}

func TestProductIndexer_SearchProducts_OwnerSkipsStatusFilter(t *testing.T) {
	var captured string
	server := newFakeES(t, &captured)
	defer server.Close()
	indexer := newIndexerForTest(t, server.URL)

	_, _, err := indexer.SearchProducts(context.Background(), dto.SearchProductsRequest{Query: "phone", IsOwner: true})

	require.NoError(t, err)
	assert.NotContains(t, captured, `"active"`)
}

func TestProductIndexer_SearchProducts_InjectionStaysData(t *testing.T) {
	var captured string
	server := newFakeES(t, &captured)
	defer server.Close()
	indexer := newIndexerForTest(t, server.URL)

	payload := `{"query":{"match_all":{}}}`
	_, _, err := indexer.SearchProducts(context.Background(), dto.SearchProductsRequest{Query: payload})

	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal([]byte(captured), &decoded))
	// The reason the payload must remain a string value is because structured
	// query building is the injection defense.
	boolQuery := decoded["query"].(map[string]any)["bool"].(map[string]any)
	must := boolQuery["must"].([]any)
	multi := must[0].(map[string]any)["multi_match"].(map[string]any)
	assert.Equal(t, payload, multi["query"])
}
