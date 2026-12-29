package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//go:generate moq -out=../../mock/MockStorageChat.go -pkg=mock . ChatStorage

// ChatStorage keeps the photos of chat messages in a private bucket.
type ChatStorage interface {
	UploadPhoto(ctx context.Context, key string, data []byte) error
	DownloadPhoto(ctx context.Context, key string) ([]byte, error)
}

var _ ChatStorage = &ChatStorageImpl{}

// ChatStorageImpl forwards chat photos to the shared S3 engine.
type ChatStorageImpl struct {
	engine *s3Engine
}

// NewChatStorage builds the chat storage port over the shared engine.
func NewChatStorage(cfg *config.Config, awsS3Client *s3.Client) *ChatStorageImpl {
	return &ChatStorageImpl{
		engine: &s3Engine{
			Cfg:         cfg,
			AWSS3Client: awsS3Client,
		},
	}
}
