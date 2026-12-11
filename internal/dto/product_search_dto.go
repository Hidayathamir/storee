package dto

type ProductSearchDocument struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	Description string   `json:"description"`
	CategoryID  int64    `json:"category_id"`
	Status      string   `json:"status"`
	Images      []string `json:"images"`
}

type SearchProductsRequest struct {
	Query      string `json:"q"`
	CategoryID *int64 `json:"category_id"`
	Limit      int    `json:"limit"       validate:"min=0"`
	Offset     int    `json:"offset"      validate:"min=0"`
	IsOwner    bool   `json:"-"`
}

type SearchProductsResponse struct {
	Items  []ProductResponse `json:"items"`
	Total  int64             `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

type ReindexProductsResponse struct {
	Indexed int64 `json:"indexed"`
}
