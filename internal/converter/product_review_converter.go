package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
)

// EntityProductReviewToDtoProductReviewResponse maps a review. The photo addresses start with fileEndpoint.
func EntityProductReviewToDtoProductReviewResponse(review entity.ProductReview, author entity.User, fileEndpoint string, res *dto.ProductReviewResponse) {
	res.ID = review.ID
	res.ProductID = review.ProductID
	res.UserID = review.UserID
	res.Author = dto.ReviewAuthor{Name: author.Name, AvatarURL: author.AvatarURL}
	res.Rating = review.Rating
	res.ReviewText = review.ReviewText
	res.Photos = make([]dto.ReviewPhotoResponse, 0, len(review.Photos))
	for _, photo := range review.Photos {
		res.Photos = append(res.Photos, dto.ReviewPhotoResponse{ID: photo.ID, URL: s3key.FileURL(fileEndpoint, photo.PhotoKey)})
	}
	res.SellerReply = review.SellerReply
	res.SellerRepliedAt = review.SellerRepliedAt
	res.CreatedAt = review.CreatedAt
	res.UpdatedAt = review.UpdatedAt
}
