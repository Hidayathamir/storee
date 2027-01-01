package dto

import "time"

// MaxReviewPhotos is the number of photos that one review can have.
const MaxReviewPhotos = 5

// ProductReviewResponse is one review. ProductName is set only in the list of a seller.
type ProductReviewResponse struct {
	ID              int64                 `json:"id"`
	ProductID       int64                 `json:"product_id"`
	ProductName     string                `json:"product_name,omitempty"`
	UserID          int64                 `json:"user_id"`
	Author          ReviewAuthor          `json:"author"`
	Rating          int                   `json:"rating"`
	ReviewText      string                `json:"review_text"`
	Photos          []ReviewPhotoResponse `json:"photos"`
	SellerReply     string                `json:"seller_reply"`
	SellerRepliedAt *time.Time            `json:"seller_replied_at"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
}

// ReviewAuthor is the public part of the user who wrote a review.
type ReviewAuthor struct {
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

type ReviewPhotoResponse struct {
	ID  int64  `json:"id"`
	URL string `json:"url"`
}

type AddReviewPhotoRequest struct {
	ReviewID  int64  `json:"-" validate:"required"`
	ProductID int64  `json:"-" validate:"required"`
	UserID    int64  `json:"-" validate:"required"`
	Data      []byte `json:"-" validate:"required"`
}

type DeleteReviewPhotoRequest struct {
	ID        int64 `json:"-" validate:"required"`
	ReviewID  int64 `json:"-" validate:"required"`
	ProductID int64 `json:"-" validate:"required"`
	UserID    int64 `json:"-" validate:"required"`
}

type ReplyToReviewRequest struct {
	ReviewID  int64  `json:"-"    validate:"required"`
	ProductID int64  `json:"-"    validate:"required"`
	UserID    int64  `json:"-"    validate:"required"`
	Text      string `json:"text" validate:"required,max=2000"`
}

// ListSellerReviewsRequest lists the reviews of all products of one seller.
type ListSellerReviewsRequest struct {
	SellerID   int64  `json:"-"          validate:"required"`
	Unanswered bool   `json:"unanswered"`
	Cursor     string `json:"cursor"`
	Limit      int    `json:"limit"      validate:"min=0"`
}

type GetMyReviewRequest struct {
	ProductID int64 `json:"-" validate:"required"`
	UserID    int64 `json:"-" validate:"required"`
}

// MyReviewResponse has the caller's own review of a product, or null. CanReview is
// true when the caller has a completed order and no review yet.
type MyReviewResponse struct {
	Review    *ProductReviewResponse `json:"review"`
	CanReview bool                   `json:"can_review"`
}

type CreateProductReviewRequest struct {
	ProductID  int64  `json:"-"           validate:"required"`
	UserID     int64  `json:"-"           validate:"required"`
	Rating     int    `json:"rating"      validate:"required,min=1,max=5"`
	ReviewText string `json:"review_text" validate:"max=2000"`
}

type UpdateProductReviewRequest struct {
	ID         int64  `json:"-"           validate:"required"`
	ProductID  int64  `json:"-"           validate:"required"`
	UserID     int64  `json:"-"           validate:"required"`
	Rating     int    `json:"rating"      validate:"required,min=1,max=5"`
	ReviewText string `json:"review_text" validate:"max=2000"`
}

// DeleteProductReviewRequest deletes a review of the actor. An admin deletes any review.
type DeleteProductReviewRequest struct {
	ID        int64 `json:"-" validate:"required"`
	ProductID int64 `json:"-" validate:"required"`
	Actor     Actor `json:"-"`
}

type ListProductReviewsRequest struct {
	ProductID  int64  `json:"-"           validate:"required"`
	Rating     int    `json:"rating"      validate:"min=0,max=5"`
	WithPhotos bool   `json:"with_photos"`
	Cursor     string `json:"cursor"`
	Limit      int    `json:"limit"       validate:"min=0"`
	Actor      Actor  `json:"-"`
}

type ListProductReviewsResponse struct {
	Items      []ProductReviewResponse `json:"items"`
	NextCursor string                  `json:"next_cursor"`
	HasMore    bool                    `json:"has_more"`
}

// ProductReviewSummaryResponse counts the reviews of a product. RatingCounts has all
// ratings from 1 to 5.
type ProductReviewSummaryResponse struct {
	ProductID        int64         `json:"product_id"`
	AverageRating    float64       `json:"average_rating"`
	ReviewCount      int64         `json:"review_count"`
	RatingCounts     map[int]int64 `json:"rating_counts"`
	PhotoReviewCount int64         `json:"photo_review_count"`
}

type GetProductReviewSummaryRequest struct {
	ProductID int64 `json:"-" validate:"required"`
	Actor     Actor `json:"-"`
}
