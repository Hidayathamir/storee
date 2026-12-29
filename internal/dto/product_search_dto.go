package dto

import "time"

// ProductSearchDocument is the Elasticsearch representation of a product.
type ProductSearchDocument struct {
	Version       int64     `json:"-"`
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Description   string    `json:"description"`
	CategoryID    int64     `json:"category_id"`
	SellerID      *int64    `json:"seller_id,omitempty"`
	Status        string    `json:"status"`
	Images        []string  `json:"images"`
	Price         *int64    `json:"price,omitempty"`
	TotalStock    int64     `json:"total_stock"`
	InStock       bool      `json:"in_stock"`
	AverageRating float64   `json:"average_rating"`
	ReviewCount   int64     `json:"review_count"`
	SoldCount     int64     `json:"sold_count"`
	CreatedAt     time.Time `json:"created_at"`
}

// MaxSearchOffset is the last offset that keeps offset plus the largest page
// inside the Elasticsearch result window of 10,000 entries.
const MaxSearchOffset = 9900

// SearchProductsRequest carries the text query, strict filters, and sort for product search.
type SearchProductsRequest struct {
	Query      string   `json:"q"           validate:"max=255"`
	CategoryID *int64   `json:"category_id"`
	SellerID   *int64   `json:"seller_id"`
	MinPrice   *int64   `json:"min_price"   validate:"omitempty,min=0"`
	MaxPrice   *int64   `json:"max_price"   validate:"omitempty,min=0"`
	MinRating  *float64 `json:"min_rating"  validate:"omitempty,min=0,max=5"`
	InStock    bool     `json:"in_stock"`
	Sort       string   `json:"sort"        validate:"omitempty,oneof=relevance price_asc price_desc newest rating best_selling"`
	Limit      int      `json:"limit"       validate:"min=0"`
	Offset     int      `json:"offset"      validate:"min=0,max=9900"`
	IsOwner    bool     `json:"-"`
}

// SearchProductsSortRelevance sorts by text relevance, then newest.
const (
	SearchProductsSortRelevance   = "relevance"
	SearchProductsSortPriceAsc    = "price_asc"
	SearchProductsSortPriceDesc   = "price_desc"
	SearchProductsSortNewest      = "newest"
	SearchProductsSortRating      = "rating"
	SearchProductsSortBestSelling = "best_selling"
)

// CategoryFacet is the matching-product count for one category.
type CategoryFacet struct {
	CategoryID int64 `json:"category_id"`
	Count      int64 `json:"count"`
}

// PriceRangeFacet is the matching-product count for one price range.
type PriceRangeFacet struct {
	From  *int64 `json:"from,omitempty"`
	To    *int64 `json:"to,omitempty"`
	Count int64  `json:"count"`
}

// SearchFacets holds aggregate counts over the full filtered result set.
type SearchFacets struct {
	Categories  []CategoryFacet   `json:"categories"`
	PriceRanges []PriceRangeFacet `json:"price_ranges"`
	MinRating   *float64          `json:"min_rating,omitempty"`
}

// SearchProductsResult is the raw search outcome before DB hydration.
type SearchProductsResult struct {
	IDs    []int64
	Total  int64
	Facets SearchFacets
}

// SearchProductsResponse is the API response for product search.
type SearchProductsResponse struct {
	Items  []ProductResponse `json:"items"`
	Total  int64             `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
	Facets SearchFacets      `json:"facets"`
}

// ReindexProductsResponse reports how many products were re-indexed.
type ReindexProductsResponse struct {
	Indexed int64 `json:"indexed"`
}

// ProductChangedEvent says that something search shows about a product changed.
// It carries no data, because the consumer reads the current state.
type ProductChangedEvent struct {
	ProductID int64 `json:"product_id" validate:"required"`
}

// ViewProductRequest says that a user opened a product.
type ViewProductRequest struct {
	UserID    int64 `json:"-" validate:"required"`
	ProductID int64 `json:"-" validate:"required"`
}

// ListViewedProductsRequest asks for the products that a user opened.
type ListViewedProductsRequest struct {
	UserID int64 `json:"-"     validate:"required"`
	Limit  int   `json:"limit" validate:"min=0,max=50"`
}

// RecommendProductsRequest asks for products like one product, or for one user.
type RecommendProductsRequest struct {
	UserID    int64  `json:"-"`
	ProductID *int64 `json:"product_id"`
	Limit     int    `json:"limit"      validate:"min=0,max=50"`
}

// ProductPicksResponse is a short list of products without pages.
type ProductPicksResponse struct {
	Items []ProductResponse `json:"items"`
}
