package search

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/indexname"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/elastic/go-elasticsearch/v8"
)

//go:generate moq -out=../../mock/MockSearchImage.go -pkg=mock . ImageSearch

type ImageSearch interface {
	IndexImage(ctx context.Context, document *dto.ImageDocument) error
	SearchImages(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error
	SearchImagesByCaption(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error
	DeleteImage(ctx context.Context, id int64) error
}

type ImageSearchImpl struct {
	client *elasticsearch.Client
}

var _ ImageSearch = &ImageSearchImpl{}

func NewImageSearch(client *elasticsearch.Client) ImageSearch {
	return &ImageSearchImpl{
		client: client,
	}
}

func (i *ImageSearchImpl) IndexImage(ctx context.Context, document *dto.ImageDocument) error {
	jsonByte, err := json.Marshal(document)
	if err != nil {
		return errkit.AddFuncName(err, "search.(*ImageSearchImpl).IndexImage")
	}

	res, err := i.client.Index(indexname.Images, bytes.NewReader(jsonByte))
	if err != nil {
		return errkit.AddFuncName(err, "search.(*ImageSearchImpl).IndexImage")
	}
	defer logkit.LogIfErrForDeferContext(ctx, res.Body.Close)

	if res.IsError() {
		err := errors.New(res.String())
		err = errkit.Wrap(err, "indexing error")
		return errkit.AddFuncName(err, "search.(*ImageSearchImpl).IndexImage")
	}

	return nil
}

// DeleteImage removes every document for an image id. IndexImage does not set a
// document id, so the hits carry auto-generated ids and a delete-by-id would
// match nothing; matching the `id` field instead also clears the duplicates a
// redelivered index event can leave behind. Deleting a document that was never
// indexed is a no-op, so this stays idempotent.
func (i *ImageSearchImpl) DeleteImage(ctx context.Context, id int64) error {
	body := map[string]any{
		"query": map[string]any{
			"term": map[string]any{"id": id},
		},
	}
	bodyByte, err := json.Marshal(body)
	if err != nil {
		return errkit.AddFuncName(err, "search.(*ImageSearchImpl).DeleteImage")
	}

	res, err := i.client.DeleteByQuery(
		[]string{indexname.Images},
		bytes.NewReader(bodyByte),
		i.client.DeleteByQuery.WithContext(ctx),
		// A missing index means there is nothing to delete, not a failure.
		i.client.DeleteByQuery.WithIgnoreUnavailable(true),
	)
	if err != nil {
		return errkit.AddFuncName(err, "search.(*ImageSearchImpl).DeleteImage")
	}
	defer logkit.LogIfErrForDeferContext(ctx, res.Body.Close)

	if res.IsError() {
		err := errors.New(res.String())
		err = errkit.Wrap(err, "delete by query error")
		return errkit.AddFuncName(err, "search.(*ImageSearchImpl).DeleteImage")
	}

	return nil
}

// searchHit is one Elasticsearch hit wrapper; only _source is needed.
type searchHit struct {
	Source dto.ImageDocument `json:"_source"`
}

type searchResponse struct {
	Hits struct {
		Hits []searchHit `json:"hits"`
	} `json:"hits"`
}

func (i *ImageSearchImpl) SearchImages(ctx context.Context, imageList *entity.ImageList, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	// Discovery order mirrors the list endpoints: newest first, tie-break by id.
	// The keyset predicate keeps pages stable across concurrent inserts.
	body := map[string]any{
		"size": limit,
		"sort": newestFirstSortClause(),
	}
	if cursorID > 0 {
		body["query"] = keysetCursorQuery(cursorCreatedAt, cursorID)
	}

	return i.search(ctx, body, imageList, "search.(*ImageSearchImpl).SearchImages")
}

// SearchImagesByCaption matches the query against the caption text and orders
// hits by relevance, tie-broken by recency + id so the keyset cursor still pages
// stably. An empty query is treated as "no filter" by the caller, so it never
// reaches here.
func (i *ImageSearchImpl) SearchImagesByCaption(ctx context.Context, imageList *entity.ImageList, query string, cursorCreatedAt time.Time, cursorID int64, limit int) error {
	filter := []any{
		map[string]any{
			"multi_match": map[string]any{
				"query":     query,
				"fields":    []any{"caption", "caption.keyword"},
				"type":      "best_fields",
				"fuzziness": "AUTO",
			},
		},
	}
	if cursorID > 0 {
		filter = append(filter, keysetCursorQuery(cursorCreatedAt, cursorID))
	}

	// _score first so the best text match leads, then newest-first among equal
	// scores. The id tie-break keeps the cursor deterministic. The keyset filter
	// (appended above) keeps pages stable the same way Explore does.
	body := map[string]any{
		"size": limit,
		"query": map[string]any{
			"bool": map[string]any{
				"must": filter,
			},
		},
		"sort": []any{
			map[string]any{"_score": map[string]any{"order": "desc"}},
			map[string]any{"created_at": map[string]any{"order": "desc"}},
			map[string]any{"id": map[string]any{"order": "desc"}},
		},
	}

	return i.search(ctx, body, imageList, "search.(*ImageSearchImpl).SearchImagesByCaption")
}

func newestFirstSortClause() []any {
	return []any{
		map[string]any{"created_at": map[string]any{"order": "desc"}},
		map[string]any{"id": map[string]any{"order": "desc"}},
	}
}

// keysetCursorQuery keeps a page stable across concurrent inserts by selecting
// everything strictly "before" the last row of the previous page: either an
// older created_at, or the same created_at with a smaller id.
func keysetCursorQuery(cursorCreatedAt time.Time, cursorID int64) map[string]any {
	return map[string]any{
		"bool": map[string]any{
			"should": []any{
				map[string]any{"range": map[string]any{"created_at": map[string]any{"lt": cursorCreatedAt}}},
				map[string]any{
					"bool": map[string]any{
						"must": []any{
							map[string]any{"term": map[string]any{"created_at": cursorCreatedAt}},
							map[string]any{"range": map[string]any{"id": map[string]any{"lt": cursorID}}},
						},
					},
				},
			},
			"minimum_should_match": 1,
		},
	}
}

func (i *ImageSearchImpl) search(ctx context.Context, body map[string]any, imageList *entity.ImageList, callSite string) error {
	bodyByte, err := json.Marshal(body)
	if err != nil {
		return errkit.AddFuncName(err, callSite)
	}

	res, err := i.client.Search(
		i.client.Search.WithContext(ctx),
		i.client.Search.WithIndex(indexname.Images),
		i.client.Search.WithBody(bytes.NewReader(bodyByte)),
	)
	if err != nil {
		return errkit.AddFuncName(err, callSite)
	}
	defer logkit.LogIfErrForDeferContext(ctx, res.Body.Close)

	if res.IsError() {
		err := errors.New(res.String())
		err = errkit.Wrap(err, "search error")
		return errkit.AddFuncName(err, callSite)
	}

	var parsed searchResponse
	err = json.NewDecoder(res.Body).Decode(&parsed)
	if err != nil {
		return errkit.AddFuncName(err, callSite)
	}

	for _, hit := range parsed.Hits.Hits {
		image := entity.Image{
			ID:           hit.Source.ID,
			UserID:       hit.Source.UserID,
			Caption:      hit.Source.Caption,
			URL:          hit.Source.URL,
			LikeCount:    hit.Source.LikeCount,
			CommentCount: hit.Source.CommentCount,
			CreatedAt:    hit.Source.CreatedAt,
			UpdatedAt:    hit.Source.UpdatedAt,
			DeletedAt:    hit.Source.DeletedAt,
		}
		*imageList = append(*imageList, image)
	}

	return nil
}
