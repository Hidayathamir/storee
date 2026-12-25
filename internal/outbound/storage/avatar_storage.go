package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//go:generate moq -out=../../mock/MockStorageAvatar.go -pkg=mock . AvatarStorage

// AvatarStorage stores one user's avatar image per upload.
type AvatarStorage interface {
	UploadFile(ctx context.Context, req dto.S3UploadFileRequest) (url string, err error)
}

var _ AvatarStorage = &AvatarStorageImpl{}

// AvatarStorageImpl forwards avatar uploads to the shared S3 engine.
type AvatarStorageImpl struct {
	engine *s3Engine
}

// NewAvatarStorage builds the avatar storage port over the shared engine.
func NewAvatarStorage(cfg *config.Config, awsS3Client *s3.Client) *AvatarStorageImpl {
	return &AvatarStorageImpl{
		engine: &s3Engine{
			Cfg:         cfg,
			AWSS3Client: awsS3Client,
		},
	}
}
