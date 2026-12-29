package storage

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/constant/bucketname"
)

// UploadPhoto stores the photo. It replaces a photo with the same key.
func (c *ChatStorageImpl) UploadPhoto(ctx context.Context, key string, data []byte) error {
	return c.engine.putBytes(ctx, bucketname.ChatPhoto, key, data)
}

// DownloadPhoto returns the bytes of a stored photo.
func (c *ChatStorageImpl) DownloadPhoto(ctx context.Context, key string) ([]byte, error) {
	return c.engine.getBytes(ctx, bucketname.ChatPhoto, key)
}
