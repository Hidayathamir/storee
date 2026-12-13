package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

func (c *ProductStorageImpl) UploadFile(ctx context.Context, req dto.S3UploadFileRequest) (url string, err error) {
	return c.engine.UploadFile(ctx, req)
}

func (c *ProductStorageImpl) PresignUploadFile(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
	return c.engine.PresignUploadFile(ctx, req)
}

func (c *ProductStorageImpl) ObjectExists(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
	return c.engine.ObjectExists(ctx, req)
}

func (c *ProductStorageImpl) DeleteObject(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
	return c.engine.DeleteObject(ctx, req)
}
