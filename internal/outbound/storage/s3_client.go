package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//go:generate moq -out=../../mock/MockClientS3.go -pkg=mock . S3Client

type S3Client interface {
	UploadFile(ctx context.Context, req dto.S3UploadFileRequest) (url string, err error)
	PresignUploadFile(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error)
	ObjectExists(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error)
	DeleteObject(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error)
}

var _ S3Client = &S3ClientImpl{}

type S3ClientImpl struct {
	Cfg         *config.Config
	AWSS3Client *s3.Client
}

func NewS3Client(cfg *config.Config, awsS3Client *s3.Client) *S3ClientImpl {
	return &S3ClientImpl{
		Cfg:         cfg,
		AWSS3Client: awsS3Client,
	}
}
