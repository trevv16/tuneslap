package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3Storage implements ObjectStorage for any S3-compatible API
type S3Storage struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucketName    string
	publicURL     string // S3_PUBLIC_URL, media bucket only
	browserURL    string // endpoint as browsers reach it; empty for AWS
	pathStyle     bool
}

// NewS3Storage creates a new S3Storage instance.
//
// Besides its arguments it reads:
//   - S3_EXTERNAL_ENDPOINT: endpoint browsers use, if it differs from endpoint
//   - S3_FORCE_PATH_STYLE: "true" or "false"; defaults to true when an endpoint is set
//   - S3_PUBLIC_URL: base URL objects in MEDIA_BUCKET are served from
func NewS3Storage(ctx context.Context, bucketName, endpoint, region, accessKey, secretKey string) (*S3Storage, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	externalEndpoint := os.Getenv("S3_EXTERNAL_ENDPOINT")
	if externalEndpoint == "" {
		externalEndpoint = endpoint
	}

	pathStyle := endpoint != ""
	if value := os.Getenv("S3_FORCE_PATH_STYLE"); value != "" {
		pathStyle, err = strconv.ParseBool(value)
		if err != nil {
			return nil, fmt.Errorf("S3_FORCE_PATH_STYLE must be true or false, got %q", value)
		}
	}

	newClient := func(baseEndpoint string) *s3.Client {
		return s3.NewFromConfig(cfg, func(o *s3.Options) {
			if baseEndpoint != "" {
				o.BaseEndpoint = aws.String(baseEndpoint)
			}
			o.UsePathStyle = pathStyle
			// Many S3-compatible servers reject the SDK's default checksums,
			// and they break presigned browser uploads.
			o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
			o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
		})
	}

	client := newClient(endpoint)
	presignBase := client
	if externalEndpoint != endpoint {
		// Signatures cover the host, so sign against the host the browser will call.
		presignBase = newClient(externalEndpoint)
	}

	publicURL := ""
	if bucketName == os.Getenv("MEDIA_BUCKET") {
		publicURL = strings.TrimRight(os.Getenv("S3_PUBLIC_URL"), "/")
	}

	return &S3Storage{
		client:        client,
		presignClient: s3.NewPresignClient(presignBase),
		bucketName:    bucketName,
		publicURL:     publicURL,
		browserURL:    strings.TrimRight(externalEndpoint, "/"),
		pathStyle:     pathStyle,
	}, nil
}

// UploadFile uploads a file from the local filesystem to S3
func (s *S3Storage) UploadFile(ctx context.Context, req UploadFileRequest) error {
	file, err := os.Open(req.FilePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	ctx, cancel := context.WithTimeout(ctx, time.Minute*5)
	defer cancel()

	uploader := manager.NewUploader(s.client)
	_, err = uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucketName),
		Key:         aws.String(req.ObjectName),
		Body:        file,
		ContentType: aws.String(req.ContentType),
	})
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	return nil
}

// DownloadFile downloads a file from S3 to the local filesystem
func (s *S3Storage) DownloadFile(ctx context.Context, objectName, destPath string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute*5)
	defer cancel()

	result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(objectName),
	})
	if err != nil {
		return fmt.Errorf("failed to get object: %w", err)
	}
	defer result.Body.Close()

	outFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, result.Body)
	if err != nil {
		return fmt.Errorf("failed to copy object data: %w", err)
	}

	return nil
}

// DeleteFile deletes a file from S3
func (s *S3Storage) DeleteFile(ctx context.Context, objectName string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(objectName),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}

	return nil
}

// FileExists checks if a file exists in S3 storage
func (s *S3Storage) FileExists(ctx context.Context, objectName string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(objectName),
	})
	if err != nil {
		// Check if it's a "not found" error
		var nsk *types.NoSuchKey
		var nskb *types.NotFound
		if errors.As(err, &nsk) || errors.As(err, &nskb) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check if object exists: %w", err)
	}

	return true, nil
}

// GenerateSignedUploadURL generates a presigned URL for uploading to S3.
// Content-Type is not part of the signature: the browser sends it unsigned.
func (s *S3Storage) GenerateSignedUploadURL(ctx context.Context, objectName, contentType string, expires time.Duration) (string, error) {
	request, err := s.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(objectName),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return request.URL, nil
}

// GenerateSignedDownloadURL generates a presigned URL for downloading from S3
func (s *S3Storage) GenerateSignedDownloadURL(ctx context.Context, objectName string, expires time.Duration) (string, error) {
	request, err := s.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(objectName),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return request.URL, nil
}

// GetBucketName returns the bucket name
func (s *S3Storage) GetBucketName() string {
	return s.bucketName
}

// GetFileURL returns the unsigned URL for a file. It is only fetchable if the
// bucket allows anonymous reads, which TuneSlap expects of the media bucket only.
func (s *S3Storage) GetFileURL(objectName string) string {
	if s.publicURL != "" {
		return s.publicURL + "/" + objectName
	}

	if s.browserURL != "" {
		if !s.pathStyle {
			if u, err := url.Parse(s.browserURL); err == nil && u.Host != "" {
				return fmt.Sprintf("%s://%s.%s%s/%s", u.Scheme, s.bucketName, u.Host, u.Path, objectName)
			}
		}
		return fmt.Sprintf("%s/%s/%s", s.browserURL, s.bucketName, objectName)
	}

	return fmt.Sprintf("https://%s.s3.amazonaws.com/%s", s.bucketName, objectName)
}
