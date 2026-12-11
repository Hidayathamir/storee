package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityProductReviewToDtoProductReviewResponse(review entity.ProductReview, res *dto.ProductReviewResponse) {
	res.ID = review.ID
	res.ProductID = review.ProductID
	res.UserID = review.UserID
	res.Rating = review.Rating
	res.ReviewText = review.ReviewText
	res.CreatedAt = review.CreatedAt
	res.UpdatedAt = review.UpdatedAt
}
