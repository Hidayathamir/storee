package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/constant/bucketname"
)

// UploadPhoto stores the photo. It replaces a photo with the same key.
func (c *ReviewStorageImpl) UploadPhoto(ctx context.Context, key string, data []byte) error {
	return c.engine.putBytes(ctx, bucketname.File, key, data)
}

// DeletePhoto removes a stored photo.
func (c *ReviewStorageImpl) DeletePhoto(ctx context.Context, key string) error {
	_, err := c.engine.DeleteObject(ctx, dto.S3DeleteObjectRequest{Bucket: bucketname.File, Key: key})
	return err
}
