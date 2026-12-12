package s3key

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/pkg/constant/bucketname"
)

const maxFilenameLength = 128

func File(username string, filename string) string {
	return fmt.Sprintf("%s/%d-%s_%s", username, time.Now().Unix(), randomSuffix(), safeFilename(filename))
}

func randomSuffix() string {
	var buf [6]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(buf[:])
}

func safeFilename(filename string) string {
	filename = strings.ReplaceAll(filename, "\\", "/")
	if i := strings.LastIndex(filename, "/"); i >= 0 {
		filename = filename[i+1:]
	}

	var b strings.Builder
	for _, r := range filename {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}

	name := strings.Trim(b.String(), ".")
	if len(name) > maxFilenameLength {
		name = name[len(name)-maxFilenameLength:]
	}
	if name == "" {
		name = "file"
	}

	return name
}

func FileURL(baseEndpoint string, key string) string {
	return fmt.Sprintf("%s/%s/%s", baseEndpoint, bucketname.File, key)
}

// KeyFromFileURL is the inverse of FileURL: it strips the base endpoint and
// bucket prefix so a stored URL can be turned back into an S3 object key.
func KeyFromFileURL(baseEndpoint string, url string) string {
	prefix := fmt.Sprintf("%s/%s/", baseEndpoint, bucketname.File)
	return strings.TrimPrefix(url, prefix)
}

func OwnedBy(key string, username string) bool {
	segments := strings.Split(key, "/")
	if len(segments) < 2 {
		return false
	}
	if segments[0] != username {
		return false
	}
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}
