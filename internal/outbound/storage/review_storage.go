package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//go:generate moq -out=../../mock/MockStorageReview.go -pkg=mock . ReviewStorage

// ReviewStorage keeps the public photos of product reviews.
type ReviewStorage interface {
	UploadPhoto(ctx context.Context, key string, data []byte) error
	DeletePhoto(ctx context.Context, key string) error
}

var _ ReviewStorage = &ReviewStorageImpl{}

// ReviewStorageImpl forwards review photos to the shared S3 engine.
type ReviewStorageImpl struct {
	engine *s3Engine
}

// NewReviewStorage builds the review storage port over the shared engine.
func NewReviewStorage(cfg *config.Config, awsS3Client *s3.Client) *ReviewStorageImpl {
	return &ReviewStorageImpl{
		engine: &s3Engine{
			Cfg:         cfg,
			AWSS3Client: awsS3Client,
		},
	}
}
