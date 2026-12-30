package storage

import (
	"context"

	"github.com/Hidayathamir/storee/pkg/constant/bucketname"
)

// UploadPhoto stores the photo. It replaces a photo with the same key.
func (r *ReturnStorageImpl) UploadPhoto(ctx context.Context, key string, data []byte) error {
	return r.engine.putBytes(ctx, bucketname.ReturnPhoto, key, data)
}

// DownloadPhoto returns the bytes of a stored photo.
func (r *ReturnStorageImpl) DownloadPhoto(ctx context.Context, key string) ([]byte, error) {
	return r.engine.getBytes(ctx, bucketname.ReturnPhoto, key)
}
