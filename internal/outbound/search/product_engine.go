package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

type productEngine struct {
	Cfg *config.Config
	ES  *esapi.API
}

const productIndexName = "products"

func (s *productEngine) IndexProduct(ctx context.Context, doc dto.ProductSearchDocument) error {
	if err := s.ensureIndex(ctx); err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).IndexProduct")
	}
	body, err := json.Marshal(doc)
	if err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).IndexProduct")
	}
	res, err := s.ES.Index(
		productIndexName,
		bytes.NewReader(body),
		s.ES.Index.WithDocumentID(strconv.FormatInt(doc.ID, 10)),
		s.ES.Index.WithRefresh("true"),
		s.ES.Index.WithContext(ctx),
	)
	if err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).IndexProduct")
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() {
		return errkit.AddFuncName(fmt.Errorf("elasticsearch index failed: status %d", res.StatusCode), "search.(*productEngine).IndexProduct")
	}
	return nil
}

func (s *productEngine) DeleteProduct(ctx context.Context, id int64) error {
	res, err := s.ES.Delete(
		productIndexName,
		strconv.FormatInt(id, 10),
		s.ES.Delete.WithRefresh("true"),
		s.ES.Delete.WithContext(ctx),
	)
	if err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).DeleteProduct")
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() && res.StatusCode != http.StatusNotFound {
		return errkit.AddFuncName(fmt.Errorf("elasticsearch delete failed: status %d", res.StatusCode), "search.(*productEngine).DeleteProduct")
	}
	return nil
}

func (s *productEngine) SearchProducts(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error) {
	if err := s.ensureIndex(ctx); err != nil {
		return nil, 0, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	query := buildSearchQuery(req)
	body, err := json.Marshal(query)
	if err != nil {
		return nil, 0, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	res, err := s.ES.Search(
		s.ES.Search.WithIndex(productIndexName),
		s.ES.Search.WithBody(bytes.NewReader(body)),
		s.ES.Search.WithContext(ctx),
	)
	if err != nil {
		return nil, 0, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() {
		return nil, 0, errkit.AddFuncName(fmt.Errorf("elasticsearch search failed: status %d", res.StatusCode), "search.(*productEngine).SearchProducts")
	}
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, 0, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	ids, total, err := parseSearchResponse(raw)
	if err != nil {
		return nil, 0, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	return ids, total, nil
}

func (s *productEngine) ensureIndex(ctx context.Context) error {
	exists, err := s.ES.Indices.Exists([]string{productIndexName}, s.ES.Indices.Exists.WithContext(ctx))
	if err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).ensureIndex")
	}
	defer func() { _ = exists.Body.Close() }()
	if exists.StatusCode == http.StatusOK {
		return nil
	}
	if exists.StatusCode != http.StatusNotFound {
		return errkit.AddFuncName(fmt.Errorf("elasticsearch exists failed: status %d", exists.StatusCode), "search.(*productEngine).ensureIndex")
	}
	mapping := `{"mappings":{"properties":{"id":{"type":"long"},"name":{"type":"text"},"slug":{"type":"keyword"},"description":{"type":"text"},"category_id":{"type":"long"},"status":{"type":"keyword"},"images":{"type":"keyword"}}}}`
	res, err := s.ES.Indices.Create(productIndexName, s.ES.Indices.Create.WithBody(strings.NewReader(mapping)), s.ES.Indices.Create.WithContext(ctx))
	if err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).ensureIndex")
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() && res.StatusCode != http.StatusBadRequest {
		return errkit.AddFuncName(fmt.Errorf("elasticsearch create index failed: status %d", res.StatusCode), "search.(*productEngine).ensureIndex")
	}
	return nil
}

func buildSearchQuery(req dto.SearchProductsRequest) map[string]any {
	must := []any{}
	if strings.TrimSpace(req.Query) != "" {
		must = append(must, map[string]any{
			"multi_match": map[string]any{
				"query":  req.Query,
				"fields": []string{"name^3", "slug^2", "description"},
				"type":   "best_fields",
			},
		})
	}
	filter := []any{}
	if !req.IsOwner {
		filter = append(filter, map[string]any{"term": map[string]any{"status": "active"}})
	}
	if req.CategoryID != nil {
		filter = append(filter, map[string]any{"term": map[string]any{"category_id": *req.CategoryID}})
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := req.Offset
	if offset < 0 {
		offset = 0
	}
	boolQuery := map[string]any{"filter": filter}
	if len(must) > 0 {
		boolQuery["must"] = must
	}
	return map[string]any{
		"query":            map[string]any{"bool": boolQuery},
		"from":             offset,
		"size":             limit,
		"track_total_hits": true,
	}
}

type searchResponse struct {
	Hits struct {
		Total struct {
			Value int64 `json:"value"`
		} `json:"total"`
		Hits []struct {
			ID string `json:"_id"`
		} `json:"hits"`
	} `json:"hits"`
}

func parseSearchResponse(raw []byte) ([]int64, int64, error) {
	var parsed searchResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, 0, errkit.AddFuncName(err, "search.parseSearchResponse")
	}
	ids := make([]int64, 0, len(parsed.Hits.Hits))
	for _, hit := range parsed.Hits.Hits {
		id, err := strconv.ParseInt(hit.ID, 10, 64)
		if err != nil {
			return nil, 0, errkit.AddFuncName(fmt.Errorf("invalid hit id %q: %w", hit.ID, err), "search.parseSearchResponse")
		}
		ids = append(ids, id)
	}
	return ids, parsed.Hits.Total.Value, nil
}
