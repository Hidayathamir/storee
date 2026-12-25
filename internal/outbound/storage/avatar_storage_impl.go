package storage

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

// UploadFile stores one avatar object and returns its public URL.
func (c *AvatarStorageImpl) UploadFile(ctx context.Context, req dto.S3UploadFileRequest) (url string, err error) {
	return c.engine.UploadFile(ctx, req)
}
