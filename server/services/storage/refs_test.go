package storage

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const owner = "000000000000000000000001"

func setS3Env(t *testing.T, env map[string]string) {
	t.Helper()
	base := map[string]string{
		"STORAGE_PROVIDER":     "s3",
		"S3_ENDPOINT":          "http://s3:8333",
		"S3_EXTERNAL_ENDPOINT": "https://media.example.com",
		"S3_PUBLIC_URL":        "",
		"S3_REGION":            "",
		"S3_FORCE_PATH_STYLE":  "",
		"S3_ACCESS_KEY":        "test-access",
		"S3_SECRET_KEY":        "test-secret",
		"MEDIA_BUCKET":         "media",
		"USER_UPLOADS_BUCKET":  "uploads",
	}
	for k, v := range env {
		base[k] = v
	}
	for k, v := range base {
		t.Setenv(k, v)
	}
	mediaStorage, userUploadsStorage = nil, nil
	t.Cleanup(func() { mediaStorage, userUploadsStorage = nil, nil })
}

func TestToRef(t *testing.T) {
	setS3Env(t, map[string]string{"S3_PUBLIC_URL": "https://cdn.example.com/"})

	cases := map[string]string{
		"https://cdn.example.com/u/audio/a.webm":                             "storage://media/u/audio/a.webm",
		"https://media.example.com/media/u/audio/a.webm":                     "storage://media/u/audio/a.webm",
		"https://media.example.com/uploads/u/audio/my song.mp3":              "storage://uploads/u/audio/my song.mp3",
		"http://s3:8333/media/u/image/a.png":                                 "storage://media/u/image/a.png",
		"https://media.example.com/uploads/u/audio/a%20b.mp3?X-Amz-Date=now": "storage://uploads/u/audio/a b.mp3",
		"https://images.unsplash.com/photo-1?w=400":                          "https://images.unsplash.com/photo-1?w=400",
		"/demo/audio/applause.mp3":                                           "/demo/audio/applause.mp3",
		"storage://media/u/audio/a.webm":                                     "storage://media/u/audio/a.webm",
		"":                                                                   "",
	}
	for in, want := range cases {
		assert.Equal(t, want, ToRef(in), in)
	}

	old := "https://old.example.net/media/u/audio/a.webm"
	assert.Equal(t, old, ToRef(old))
	assert.Equal(t, "storage://media/u/audio/a.webm", ToRef(old, "https://old.example.net"))
}

func TestResolveURL(t *testing.T) {
	setS3Env(t, map[string]string{"S3_PUBLIC_URL": "https://cdn.example.com"})

	assert.Equal(t, "https://cdn.example.com/u/audio/a.webm",
		ResolveURL("storage://media/u/audio/a.webm", owner))

	signed := ResolveURL("storage://uploads/"+owner+"/audio/a.mp3", owner)
	assert.True(t, strings.HasPrefix(signed, "https://media.example.com/uploads/"+owner+"/audio/a.mp3?"), signed)
	assert.Contains(t, signed, "X-Amz-Signature=")

	// Another user's object, and a traversal attempt, are never signed.
	for _, key := range []string{"someoneelse/audio/a.mp3", owner + "/../someoneelse/a.mp3"} {
		assert.NotContains(t, ResolveURL("storage://uploads/"+key, owner), "X-Amz-Signature")
	}

	assert.Equal(t, "https://elsewhere.example/a.png", ResolveURL("https://elsewhere.example/a.png", owner))
}

func TestPresignedUploadHasNoChecksum(t *testing.T) {
	setS3Env(t, nil)
	client, err := GetUserUploadsStorage()
	require.NoError(t, err)

	signed, err := client.GenerateSignedUploadURL(context.Background(), "u/audio/a.mp3", "audio/mpeg", downloadTTL)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(signed, "https://media.example.com/uploads/u/audio/a.mp3?"), signed)
	assert.NotContains(t, strings.ToLower(signed), "checksum")
}

func TestGetFileURLStyles(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"path style", nil, "https://media.example.com/media/k"},
		{"virtual host", map[string]string{"S3_FORCE_PATH_STYLE": "false"}, "https://media.media.example.com/k"},
		{"aws", map[string]string{"S3_ENDPOINT": "", "S3_EXTERNAL_ENDPOINT": ""}, "https://media.s3.amazonaws.com/k"},
		{"public url", map[string]string{"S3_PUBLIC_URL": "https://cdn.example.com/base/"}, "https://cdn.example.com/base/k"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setS3Env(t, tc.env)
			client, err := GetMediaStorage()
			require.NoError(t, err)
			assert.Equal(t, tc.want, client.GetFileURL("k"))
		})
	}
}

func TestInvalidPathStyle(t *testing.T) {
	setS3Env(t, map[string]string{"S3_FORCE_PATH_STYLE": "maybe"})
	_, err := GetMediaStorage()
	assert.ErrorContains(t, err, "S3_FORCE_PATH_STYLE")
}
