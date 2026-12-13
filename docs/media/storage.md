# Storage

TuneSlap uses a pluggable storage interface. The default provider works with any
S3-compatible API. Google Cloud Storage is also supported. To set storage up for
a deployment, follow [Object storage](../SELF_HOSTING.md#object-storage) in the
self-hosting guide, which also lists every `S3_*` setting.

## Providers

### S3-Compatible (Default)

`STORAGE_PROVIDER=s3`, or unset.

### Google Cloud Storage

Set `STORAGE_PROVIDER=gcs`, plus:

- `GOOGLE_PRIVATE_KEY_PATH`: service account key file, used to sign URLs. It
  [must be readable by UID 10001](../DEPLOYMENT.md#key-file-permissions)
- `GOOGLE_APPLICATION_CREDENTIALS`: optional, otherwise default credentials
- `GOOGLE_SERVICE_ACCOUNT_EMAIL`: required by the config check
- `USER_UPLOADS_BUCKET` and `MEDIA_BUCKET`

## Two-Bucket Architecture

TuneSlap uses two separate buckets:

1. **User Uploads Bucket** (`USER_UPLOADS_BUCKET`)
   - Receives raw files uploaded directly from the frontend
   - Files are temporary and can be deleted after processing
   - Configured with short retention if desired

2. **Media Bucket** (`MEDIA_BUCKET`)
   - Stores processed/normalized files
   - Served to users for playback
   - Should have longer retention and CDN if needed

## ObjectStorage Interface

All storage providers implement this interface (defined in `server/services/storage/storage.go`):

```go
type ObjectStorage interface {
    UploadFile(ctx context.Context, req UploadFileRequest) error
    DownloadFile(ctx context.Context, objectName, destPath string) error
    DeleteFile(ctx context.Context, objectName string) error
    GenerateSignedUploadURL(ctx context.Context, objectName, contentType string, expires time.Duration) (string, error)
    GenerateSignedDownloadURL(ctx context.Context, objectName string, expires time.Duration) (string, error)
    GetBucketName() string
    GetFileURL(objectName string) string
}
```

## Object Key Structure

Files are stored using this key pattern:

```
{userId}/{mediaType}/{fileName}
```

Examples:

- `abc123/audio/intro-music.mp3`
- `abc123/image/logo.png`

The helper function `storage.GetMediaKey()` generates these keys.

## What the database stores

URL fields hold references to objects, not addresses:

- `storage://media/{key}`: resolved to the public URL of the media bucket
- `storage://uploads/{key}`: resolved to a signed URL that expires after six
  hours, and only for keys under the record owner's prefix

Anything else, such as an external image address, is stored as given. The
conversion lives in `server/services/storage/refs.go`: `ToRef` on the way in,
`ResolveURL` on the way out. Records written by older versions are converted by
[`migrate-storage-urls`](../SELF_HOSTING.md#upgrading).

## Related

- [Upload Flow](./upload-flow.md) - How uploads use storage
- [Processing](./processing.md) - How processed files are stored
