package search_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Hidayathamir/storee/internal/outbound/search"
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/stretchr/testify/require"
)

// deleter is the de-index capability the usecase asserts for; it is not part of
// search.ImageSearch so implementations and mocks are not forced to grow it.
type deleter interface {
	DeleteImage(ctx context.Context, id int64) error
}

func TestImageSearchImpl_DeleteImage_RequestShape(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(body, &gotBody))
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"deleted":1}`))
	}))
	defer srv.Close()

	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{srv.URL}})
	require.NoError(t, err)

	imageSearch, ok := search.NewImageSearch(client).(deleter)
	require.True(t, ok)

	err = imageSearch.DeleteImage(context.Background(), 76)

	require.NoError(t, err)
	require.Equal(t, http.MethodPost, gotMethod)
	require.Equal(t, "/images/_delete_by_query", gotPath)

	// Documents are indexed with auto-generated ids, so the selector must be the
	// id field rather than the document id.
	expected := map[string]any{
		"query": map[string]any{
			"term": map[string]any{"id": float64(76)},
		},
	}
	require.Equal(t, expected, gotBody)
}

func TestImageSearchImpl_DeleteImage_Fail_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"boom","status":500}`))
	}))
	defer srv.Close()

	client, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{srv.URL}})
	require.NoError(t, err)

	imageSearch, ok := search.NewImageSearch(client).(deleter)
	require.True(t, ok)

	err = imageSearch.DeleteImage(context.Background(), 76)

	require.Error(t, err)
}
