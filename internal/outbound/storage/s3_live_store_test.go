package storage_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/internal/testkit"
	"github.com/Hidayathamir/storee/pkg/constant/bucketname"
	"github.com/stretchr/testify/require"
)

func probeStorage(t *testing.T) (*config.Config, storage.ProductStorage) {
	t.Helper()
	cfg := testkit.DisposableStorage(t, "../../..")
	return cfg, storage.NewProductStorage(cfg, provider.NewAWSS3Client(cfg))
}

// TestS3DeleteAbsentKey verifies that DeleteObject on a missing key succeeds,
// so a repeated delete is harmless. It needs PROBE_S3=1 and a disposable stack.
func TestS3DeleteAbsentKey(t *testing.T) {
	cfg, client := probeStorage(t)
	for i := range 2 {
		_, err := client.DeleteObject(context.Background(), dto.S3DeleteObjectRequest{
			Bucket: bucketname.File,
			Key:    "probe/" + cfg.GetDatabaseName() + "/absent.jpg",
		})
		require.NoError(t, err, "absent-key delete #%d must succeed", i+1)
	}
}

// TestS3SignedUploadIsCreateOnly verifies that a signed URL works with the
// header that the image proxy adds, and that it cannot replace a stored file.
func TestS3SignedUploadIsCreateOnly(t *testing.T) {
	cfg, client := probeStorage(t)
	ctx := context.Background()
	key := "probe/" + cfg.GetDatabaseName() + "/signed.jpg"
	t.Cleanup(func() {
		_, err := client.DeleteObject(ctx, dto.S3DeleteObjectRequest{Bucket: bucketname.File, Key: key})
		require.NoError(t, err)
	})
	signed, err := client.PresignUploadFile(ctx, dto.S3PresignUploadRequest{Key: key, ContentType: "image/jpeg", ExpiresIn: time.Minute})
	require.NoError(t, err)

	put := func(body string) int {
		req, err := http.NewRequest(http.MethodPut, signed.UploadURL, strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "image/jpeg")
		req.Header.Set("If-None-Match", "*")
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		return res.StatusCode
	}
	require.Equal(t, http.StatusOK, put("first"))
	require.Equal(t, http.StatusPreconditionFailed, put("replacement"))
}
