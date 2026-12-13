package storage

// The database stores bucket-relative references instead of full URLs, so the
// storage endpoint, public domain or bucket name can change without rewriting data:
//
//	storage://media/<key>    object in MEDIA_BUCKET, served from a public URL
//	storage://uploads/<key>  object in USER_UPLOADS_BUCKET, served with a signed URL
//
// Values that are not storage URLs (external images, rows written before this
// format) are stored and returned unchanged.

import (
	"context"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	refPrefix   = "storage://"
	refMedia    = "media"
	refUploads  = "uploads"
	downloadTTL = 6 * time.Hour
)

type urlBase struct {
	prefix string
	kind   string
}

// storageBases lists the URL prefixes that point into our two buckets.
// extraEndpoints are old S3 endpoints that existing rows may still use.
func storageBases(extraEndpoints []string) []urlBase {
	var bases []urlBase
	add := func(prefix, kind string) {
		bases = append(bases, urlBase{prefix: strings.TrimRight(prefix, "/") + "/", kind: kind})
	}

	buckets := []struct{ kind, name string }{
		{refMedia, os.Getenv("MEDIA_BUCKET")},
		{refUploads, os.Getenv("USER_UPLOADS_BUCKET")},
	}

	if publicURL := os.Getenv("S3_PUBLIC_URL"); publicURL != "" && buckets[0].name != "" {
		add(publicURL, refMedia)
	}

	endpoints := append([]string{os.Getenv("S3_EXTERNAL_ENDPOINT"), os.Getenv("S3_ENDPOINT")}, extraEndpoints...)
	region := os.Getenv("S3_REGION")
	if region == "" {
		region = "us-east-1"
	}

	for _, b := range buckets {
		if b.name == "" {
			continue
		}
		if ProviderType(os.Getenv("STORAGE_PROVIDER")) == ProviderGCS {
			add("https://storage.googleapis.com/"+b.name, b.kind)
		}
		for _, endpoint := range endpoints {
			if endpoint == "" {
				continue
			}
			endpoint = strings.TrimRight(endpoint, "/")
			add(endpoint+"/"+b.name, b.kind)
			if u, err := url.Parse(endpoint); err == nil && u.Host != "" {
				add(u.Scheme+"://"+b.name+"."+u.Host+u.Path, b.kind)
			}
		}
		add("https://"+b.name+".s3.amazonaws.com", b.kind)
		add("https://"+b.name+".s3."+region+".amazonaws.com", b.kind)
	}

	return bases
}

// ToRef converts a URL that points into our storage to a reference.
// Anything else is returned unchanged.
func ToRef(value string, extraEndpoints ...string) string {
	if value == "" || strings.HasPrefix(value, refPrefix) {
		return value
	}

	var match urlBase
	for _, b := range storageBases(extraEndpoints) {
		if strings.HasPrefix(value, b.prefix) && len(b.prefix) > len(match.prefix) {
			match = b
		}
	}
	if match.prefix == "" {
		return value
	}

	key := strings.TrimPrefix(value, match.prefix)
	// A signed URL carries a percent-encoded key and an expiring query string.
	if path, query, found := strings.Cut(key, "?"); found && strings.Contains(query, "X-Amz-") {
		key = path
		if decoded, err := url.PathUnescape(path); err == nil {
			key = decoded
		}
	}
	if key == "" {
		return value
	}

	return refPrefix + match.kind + "/" + key
}

func parseRef(value string) (kind, key string, ok bool) {
	rest, found := strings.CutPrefix(value, refPrefix)
	if !found {
		return "", "", false
	}
	kind, key, found = strings.Cut(rest, "/")
	if !found || key == "" || (kind != refMedia && kind != refUploads) {
		return "", "", false
	}
	return kind, key, true
}

func storageForKind(kind string) (ObjectStorage, error) {
	if kind == refMedia {
		return GetMediaStorage()
	}
	return GetUserUploadsStorage()
}

// PlainURL converts a reference back to an unsigned URL on the current storage.
// Anything that is not a reference is returned unchanged.
func PlainURL(value string) string {
	kind, key, ok := parseRef(value)
	if !ok {
		return value
	}
	client, err := storageForKind(kind)
	if err != nil {
		return value
	}
	return client.GetFileURL(key)
}

// ResolveURL turns a stored value into a URL a browser can fetch.
// ownerID is the user that owns the record holding the value. The uploads bucket
// is private, so a signed URL is issued only for keys under that user's prefix.
func ResolveURL(value, ownerID string) string {
	kind, key, ok := parseRef(value)
	if !ok || kind != refUploads || !ownedBy(key, ownerID) {
		return PlainURL(value)
	}

	client, err := GetUserUploadsStorage()
	if err != nil {
		return value
	}
	signed, err := client.GenerateSignedDownloadURL(context.Background(), key, downloadTTL)
	if err != nil {
		return PlainURL(value)
	}
	return signed
}

func ownedBy(key, ownerID string) bool {
	if ownerID == "" || !strings.HasPrefix(key, ownerID+"/") {
		return false
	}
	for _, part := range strings.Split(key, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}
