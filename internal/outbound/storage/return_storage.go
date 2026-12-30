package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//go:generate moq -out=../../mock/MockStorageReturn.go -pkg=mock . ReturnStorage

// ReturnStorage keeps the photos of return requests in a private bucket.
type ReturnStorage interface {
	UploadPhoto(ctx context.Context, key string, data []byte) error
	DownloadPhoto(ctx context.Context, key string) ([]byte, error)
}

var _ ReturnStorage = &ReturnStorageImpl{}

// ReturnStorageImpl forwards return photos to the shared S3 engine.
type ReturnStorageImpl struct {
	engine *s3Engine
}

// NewReturnStorage builds the return storage port over the shared engine.
func NewReturnStorage(cfg *config.Config, awsS3Client *s3.Client) *ReturnStorageImpl {
	return &ReturnStorageImpl{
		engine: &s3Engine{
			Cfg:         cfg,
			AWSS3Client: awsS3Client,
		},
	}
}
