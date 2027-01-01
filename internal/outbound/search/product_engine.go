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

// The reason the index keeps the v2 suffix is because v1 used a keyword slug and
// carried no price, stock, or rating fields; a new name forces a clean rebuild.
const productIndexName = "products-v2"

// productIndexMapping is the v2 index definition.
const productIndexMapping = `{
	"settings": {
		"index.max_ngram_diff": 20,
		"analysis": {
			"analyzer": {
				"product_ngram": {
					"tokenizer": "product_ngram_tokenizer",
					"filter": ["lowercase"]
				}
			},
			"tokenizer": {
				"product_ngram_tokenizer": {
					"type": "ngram",
					"min_gram": 2,
					"max_gram": 20,
					"token_chars": ["letter", "digit"]
				}
			}
		}
	},
	"mappings": {
		"properties": {
			"id": {"type": "long"},
			"name": {
				"type": "text",
				"fields": {
					"ngram": {"type": "text", "analyzer": "product_ngram"}
				}
			},
			"slug": {
				"type": "text",
				"fields": {
					"ngram": {"type": "text", "analyzer": "product_ngram"},
					"keyword": {"type": "keyword"}
				}
			},
			"description": {
				"type": "text",
				"fields": {
					"ngram": {"type": "text", "analyzer": "product_ngram"}
				}
			},
			"category_id": {"type": "long"},
			"seller_id": {"type": "long"},
			"status": {"type": "keyword"},
			"images": {"type": "keyword"},
			"price": {"type": "long"},
			"total_stock": {"type": "long"},
			"in_stock": {"type": "boolean"},
			"average_rating": {"type": "float"},
			"review_count": {"type": "long"},
			"sold_count": {"type": "long"},
			"created_at": {"type": "date"}
		}
	}
}`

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
		s.ES.Index.WithVersion(int(doc.Version)),
		s.ES.Index.WithVersionType("external_gte"),
		s.ES.Index.WithRefresh("true"),
		s.ES.Index.WithContext(ctx),
	)
	if err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).IndexProduct")
	}
	defer func() { _ = res.Body.Close() }()
	// The reason a conflict is a success is because search already has a newer entry.
	if res.IsError() && res.StatusCode != http.StatusConflict {
		return errkit.AddFuncName(fmt.Errorf("elasticsearch index failed: status %d", res.StatusCode), "search.(*productEngine).IndexProduct")
	}
	return nil
}

func (s *productEngine) DeleteProduct(ctx context.Context, id int64, version int64) error {
	// The reason the index is created first is because a delete with an external version would create it without the mapping.
	if err := s.ensureIndex(ctx); err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).DeleteProduct")
	}
	res, err := s.ES.Delete(
		productIndexName,
		strconv.FormatInt(id, 10),
		s.ES.Delete.WithVersion(int(version)),
		s.ES.Delete.WithVersionType("external_gte"),
		s.ES.Delete.WithRefresh("true"),
		s.ES.Delete.WithContext(ctx),
	)
	if err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).DeleteProduct")
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() && res.StatusCode != http.StatusNotFound && res.StatusCode != http.StatusConflict {
		return errkit.AddFuncName(fmt.Errorf("elasticsearch delete failed: status %d", res.StatusCode), "search.(*productEngine).DeleteProduct")
	}
	return nil
}

func (s *productEngine) SearchProducts(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
	if err := s.ensureIndex(ctx); err != nil {
		return dto.SearchProductsResult{}, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	query := buildSearchQuery(req)
	body, err := json.Marshal(query)
	if err != nil {
		return dto.SearchProductsResult{}, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	res, err := s.ES.Search(
		s.ES.Search.WithIndex(productIndexName),
		s.ES.Search.WithBody(bytes.NewReader(body)),
		s.ES.Search.WithContext(ctx),
	)
	if err != nil {
		return dto.SearchProductsResult{}, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() {
		return dto.SearchProductsResult{}, errkit.AddFuncName(fmt.Errorf("elasticsearch search failed: status %d", res.StatusCode), "search.(*productEngine).SearchProducts")
	}
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return dto.SearchProductsResult{}, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	result, err := parseSearchResponse(raw)
	if err != nil {
		return dto.SearchProductsResult{}, errkit.AddFuncName(err, "search.(*productEngine).SearchProducts")
	}
	return result, nil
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
	res, err := s.ES.Indices.Create(productIndexName, s.ES.Indices.Create.WithBody(strings.NewReader(productIndexMapping)), s.ES.Indices.Create.WithContext(ctx))
	if err != nil {
		return errkit.AddFuncName(err, "search.(*productEngine).ensureIndex")
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return errkit.AddFuncName(fmt.Errorf("elasticsearch create index failed: status %d: %s", res.StatusCode, strings.TrimSpace(string(body))), "search.(*productEngine).ensureIndex")
	}
	return nil
}

// The reason text search matches whole terms on the base fields only is
// because the ngram sub-fields tokenize a query into overlapping 2-grams, so
// with operator=or any common gram (e.g. "on" inside "zzqx-nonsense") matches
// unrelated products and a nonsense query returns the catalog. The ngram
// sub-fields stay in the index mapping for possible partial-word queries but
// are deliberately not queried here.
func buildSearchQuery(req dto.SearchProductsRequest) map[string]any {
	filter := buildFilters(req)

	boolQuery := map[string]any{"filter": filter}
	if strings.TrimSpace(req.Query) != "" {
		// The reason only the name accepts typing errors is because a long description always has a word that is close to the query, so "sepatu" found pens.
		boolQuery["must"] = []any{
			map[string]any{"bool": map[string]any{"should": []any{
				map[string]any{"multi_match": map[string]any{
					"query":         req.Query,
					"fields":        []string{"name^3", "slug^2"},
					"type":          "best_fields",
					"fuzziness":     "AUTO:4,8",
					"prefix_length": 1,
					"operator":      "or",
				}},
				map[string]any{"match": map[string]any{
					"description": map[string]any{"query": req.Query, "operator": "and"},
				}},
			}}},
		}
	}

	query := map[string]any{
		"query":            map[string]any{"bool": boolQuery},
		"aggs":             buildAggregations(),
		"from":             normalizedOffset(req.Offset),
		"size":             normalizedLimit(req.Limit),
		"track_total_hits": true,
	}
	if sort := buildSort(req); sort != nil {
		query["sort"] = sort
	}
	return query
}

func buildFilters(req dto.SearchProductsRequest) []any {
	filter := []any{}
	if !req.IsOwner {
		filter = append(filter, map[string]any{"term": map[string]any{"status": "active"}})
	}
	if req.CategoryID != nil {
		filter = append(filter, map[string]any{"term": map[string]any{"category_id": *req.CategoryID}})
	}
	if req.SellerID != nil {
		filter = append(filter, map[string]any{"term": map[string]any{"seller_id": *req.SellerID}})
	}
	if req.MinPrice != nil || req.MaxPrice != nil {
		rangeQuery := map[string]any{}
		if req.MinPrice != nil {
			rangeQuery["gte"] = *req.MinPrice
		}
		if req.MaxPrice != nil {
			rangeQuery["lte"] = *req.MaxPrice
		}
		filter = append(filter, map[string]any{"range": map[string]any{"price": rangeQuery}})
	}
	if req.MinRating != nil {
		filter = append(filter, map[string]any{"range": map[string]any{"average_rating": map[string]any{"gte": *req.MinRating}}})
	}
	if req.InStock {
		filter = append(filter, map[string]any{"term": map[string]any{"in_stock": true}})
	}
	return filter
}

// buildSort ends every order with the id, so equal products keep one order and
// cannot repeat or vanish between pages.
func buildSort(req dto.SearchProductsRequest) []any {
	return append(sortFields(req), map[string]any{"id": map[string]any{"order": "desc"}})
}

func sortFields(req dto.SearchProductsRequest) []any {
	switch req.Sort {
	// The reason price sorts lead with price itself is because an in_stock
	// pre-sort buckets out-of-stock products last, so prices jump back up
	// (asc) or down (desc) at the bucket boundary and the result is not
	// monotonic in price.
	case dto.SearchProductsSortPriceAsc:
		return []any{
			map[string]any{"price": map[string]any{"order": "asc", "missing": "_last"}},
			map[string]any{"in_stock": map[string]any{"order": "desc"}},
			map[string]any{"_score": map[string]any{"order": "desc"}},
		}
	case dto.SearchProductsSortPriceDesc:
		return []any{
			map[string]any{"price": map[string]any{"order": "desc", "missing": "_last"}},
			map[string]any{"in_stock": map[string]any{"order": "desc"}},
			map[string]any{"_score": map[string]any{"order": "desc"}},
		}
	case dto.SearchProductsSortNewest:
		return []any{
			map[string]any{"created_at": map[string]any{"order": "desc", "missing": "_last"}},
			map[string]any{"_score": map[string]any{"order": "desc"}},
		}
	case dto.SearchProductsSortBestSelling:
		return []any{
			// The reason the type is given is because an index from before this field has no mapping for it.
			map[string]any{"sold_count": map[string]any{"order": "desc", "missing": "_last", "unmapped_type": "long"}},
			map[string]any{"_score": map[string]any{"order": "desc"}},
		}
	case dto.SearchProductsSortRating:
		return []any{
			map[string]any{"average_rating": map[string]any{"order": "desc"}},
			map[string]any{"review_count": map[string]any{"order": "desc"}},
			map[string]any{"_score": map[string]any{"order": "desc"}},
		}
	default:
		if strings.TrimSpace(req.Query) != "" {
			return []any{
				map[string]any{"_score": map[string]any{"order": "desc"}},
				map[string]any{"in_stock": map[string]any{"order": "desc"}},
			}
		}
		return []any{
			map[string]any{"in_stock": map[string]any{"order": "desc"}},
			map[string]any{"created_at": map[string]any{"order": "desc", "missing": "_last"}},
		}
	}
}

func buildAggregations() map[string]any {
	aggs := map[string]any{
		"categories": map[string]any{
			"terms": map[string]any{
				"field": "category_id",
				"size":  25,
			},
		},
		"price_ranges": map[string]any{
			"range": map[string]any{
				"field": "price",
				"ranges": []map[string]any{
					{"to": int64(100_000)},
					{"from": int64(100_000), "to": int64(500_000)},
					{"from": int64(500_000), "to": int64(1_000_000)},
					{"from": int64(1_000_000), "to": int64(5_000_000)},
					{"from": int64(5_000_000)},
				},
			},
		},
	}
	return aggs
}

func normalizedLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func normalizedOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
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
	Aggregations struct {
		Categories struct {
			Buckets []struct {
				Key   int64 `json:"key"`
				Count int64 `json:"doc_count"`
			} `json:"buckets"`
		} `json:"categories"`
		PriceRanges struct {
			Buckets []struct {
				From  *float64 `json:"from,omitempty"`
				To    *float64 `json:"to,omitempty"`
				Count int64    `json:"doc_count"`
			} `json:"buckets"`
		} `json:"price_ranges"`
	} `json:"aggregations"`
}

func parseSearchResponse(raw []byte) (dto.SearchProductsResult, error) {
	var parsed searchResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return dto.SearchProductsResult{}, errkit.AddFuncName(err, "search.parseSearchResponse")
	}
	result := dto.SearchProductsResult{
		IDs:   make([]int64, 0, len(parsed.Hits.Hits)),
		Total: parsed.Hits.Total.Value,
	}
	for _, hit := range parsed.Hits.Hits {
		id, err := strconv.ParseInt(hit.ID, 10, 64)
		if err != nil {
			return dto.SearchProductsResult{}, errkit.AddFuncName(fmt.Errorf("invalid hit id %q: %w", hit.ID, err), "search.parseSearchResponse")
		}
		result.IDs = append(result.IDs, id)
	}
	for _, bucket := range parsed.Aggregations.Categories.Buckets {
		result.Facets.Categories = append(result.Facets.Categories, dto.CategoryFacet{
			CategoryID: bucket.Key,
			Count:      bucket.Count,
		})
	}
	for _, bucket := range parsed.Aggregations.PriceRanges.Buckets {
		facet := dto.PriceRangeFacet{Count: bucket.Count}
		if bucket.From != nil {
			from := int64(*bucket.From)
			facet.From = &from
		}
		if bucket.To != nil {
			to := int64(*bucket.To)
			facet.To = &to
		}
		result.Facets.PriceRanges = append(result.Facets.PriceRanges, facet)
	}
	if result.Facets.Categories == nil {
		result.Facets.Categories = []dto.CategoryFacet{}
	}
	if result.Facets.PriceRanges == nil {
		result.Facets.PriceRanges = []dto.PriceRangeFacet{}
	}
	return result, nil
}
