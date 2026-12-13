package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//go:generate moq -out=../../mock/MockStorageProduct.go -pkg=mock . ProductStorage

type ProductStorage interface {
	UploadFile(ctx context.Context, req dto.S3UploadFileRequest) (url string, err error)
	PresignUploadFile(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error)
	ObjectExists(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error)
	DeleteObject(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error)
}

var _ ProductStorage = &ProductStorageImpl{}

type ProductStorageImpl struct {
	engine *s3Engine
}

func NewProductStorage(cfg *config.Config, awsS3Client *s3.Client) *ProductStorageImpl {
	return &ProductStorageImpl{
		engine: &s3Engine{
			Cfg:         cfg,
			AWSS3Client: awsS3Client,
		},
	}
}
