package s3key_test

import (
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/pkg/constant/s3key"
)

func TestImageBuildsDistinctKeysForRepeatedUploads(t *testing.T) {
	first := s3key.Image("bob", "photo.jpg")
	second := s3key.Image("bob", "photo.jpg")

	if first == second {
		t.Fatalf("two presigns produced the same key: %q", first)
	}
	if !strings.HasPrefix(first, "bob/") || !strings.HasPrefix(second, "bob/") {
		t.Fatalf("key is not namespaced by user: %q, %q", first, second)
	}
}

func TestImageKeepsClientFilenameInsideTheUserPrefix(t *testing.T) {
	cases := map[string]string{
		"../../etc/passwd": "passwd",
		"dir/photo.png":    "photo.png",
		"photo one.jpg":    "photo_one.jpg",
		"photo?x=1#frag":   "photo_x_1_frag",
	}

	for filename, wantSuffix := range cases {
		key := s3key.Image("bob", filename)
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
