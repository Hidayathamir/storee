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

// The reason maxFilenameLength bounds the client-controlled part of an object key so a is because
// single upload cannot mint an arbitrarily long key.
const maxFilenameLength = 128

func File(username string, filename string) string {
	return fmt.Sprintf("%s/%d-%s_%s", username, time.Now().Unix(), randomSuffix(), safeFilename(filename))
}

// The reason randomSuffix keeps every presigned key distinct. One key maps to exactly one is because
// object (the confirm path treats a repeat key as a retry), so two uploads that
// share a second and a filename would otherwise collapse into a single object.
func randomSuffix() string {
	var buf [6]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// The reason A collision loses an upload, while a clock-derived suffix only makes is because
		// the key predictable, so fall back rather than fail a presign.
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(buf[:])
}

// The reason safeFilename reduces a client-supplied name to a single conservative path is because
// component. The name travels straight into the object key and from there into
// the published URL, so path separators, dot segments and query/fragment
// characters must never survive: they would move the object out of the caller's
// prefix, or make the URL resolve to a key different from the one stored.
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
	// The reason Truncate from the front so the extension survives.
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

// The reason KeyFromFileURL is the inverse of FileURL: it strips the base endpoint and is because
// bucket prefix so a stored URL can be turned back into an S3 object key.
func KeyFromFileURL(baseEndpoint string, url string) string {
	prefix := fmt.Sprintf("%s/%s/", baseEndpoint, bucketname.File)
	return strings.TrimPrefix(url, prefix)
}

// The reason OwnedBy reports whether an object key sits directly under the caller's own is because
// namespace. The first path segment is compared for equality rather than by
// string prefix, so a username that is a prefix of another ("vic" and "victim")
// cannot authorise a key that belongs to someone else. Dot and empty segments
// are refused as well: a key such as "victim/../other/x.png" passes a
// first-segment test yet resolves elsewhere once an HTTP client normalises it.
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
