package s3key_test

import (
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/pkg/constant/s3key"
)

func TestFileBuildsDistinctKeysForRepeatedUploads(t *testing.T) {
	first := s3key.File("bob", "photo.jpg")
	second := s3key.File("bob", "photo.jpg")

	if first == second {
		t.Fatalf("two presigns produced the same key: %q", first)
	}
	if !strings.HasPrefix(first, "bob/") || !strings.HasPrefix(second, "bob/") {
		t.Fatalf("key is not namespaced by user: %q, %q", first, second)
	}
}

func TestFileKeepsClientFilenameInsideTheUserPrefix(t *testing.T) {
	cases := map[string]string{
		"../../etc/passwd": "passwd",
		"dir/photo.png":    "photo.png",
		"photo one.jpg":    "photo_one.jpg",
		"photo?x=1#frag":   "photo_x_1_frag",
	}

	for filename, wantSuffix := range cases {
		key := s3key.File("bob", filename)
		if !strings.HasPrefix(key, "bob/") {
			t.Errorf("%q escaped the user prefix: %q", filename, key)
		}
		if !strings.HasSuffix(key, wantSuffix) {
			t.Errorf("%q: want suffix %q, got %q", filename, wantSuffix, key)
		}
		if strings.Contains(key, "..") || strings.Contains(key, "?") {
			t.Errorf("%q produced a dangerous key: %q", filename, key)
		}
	}
}

func TestRewritePresignURLSwapsEndpoint(t *testing.T) {
	url := "http://minio:9000/image/bob/photo.jpg?X-Amz-Signature=abc"
	got := s3key.RewritePresignURL(url, "http://minio:9000", "http://localhost:23001/image")
	want := "http://localhost:23001/image/image/bob/photo.jpg?X-Amz-Signature=abc"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestKeyFromFileURLFallbackBrowserShape(t *testing.T) {
	got := s3key.KeyFromFileURL([]string{"http://minio:9000"}, "http://localhost:9999/image/image/bob/x.jpg")
	if got != "bob/x.jpg" {
		t.Fatalf("got %q, want bob/x.jpg", got)
	}
}

func TestKeyFromFileURLFallbackKeepsNestedKey(t *testing.T) {
	got := s3key.KeyFromFileURL([]string{"http://other:9000"}, "http://localhost:9100/image/bob/image/x.jpg")
	if got != "bob/image/x.jpg" {
		t.Fatalf("got %q, want bob/image/x.jpg", got)
	}
}

func TestInFolder(t *testing.T) {
	for key, want := range map[string]bool{
		"products/5/a.jpg": true, "products/55/a.jpg": false, "avatars/5/a.jpg": false,
		"products/5/": false, "products/5/..": false, "products/5/../6/a.jpg": false, "": false,
	} {
		if s3key.InFolder(key, "products/5") != want {
			t.Errorf("InFolder(%q) is not %v", key, want)
		}
	}
}
