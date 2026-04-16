package vault

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/rs/zerolog/log"
)

// StorageClient wraps a MinIO client for document storage operations.
type StorageClient struct {
	client *minio.Client
	bucket string
}

// NewStorageClient creates and initializes a MinIO storage client.
// It ensures the target bucket exists, creating it if necessary.
func NewStorageClient(endpoint, accessKey, secretKey, bucket string) (*StorageClient, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: false, // use true in production with TLS
	})
	if err != nil {
		return nil, fmt.Errorf("create minio client: %w", err)
	}

	sc := &StorageClient{
		client: client,
		bucket: bucket,
	}

	// Ensure bucket exists on startup
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := sc.ensureBucket(ctx); err != nil {
		return nil, fmt.Errorf("ensure bucket: %w", err)
	}

	return sc, nil
}

// ensureBucket creates the bucket if it does not already exist.
func (sc *StorageClient) ensureBucket(ctx context.Context) error {
	exists, err := sc.client.BucketExists(ctx, sc.bucket)
	if err != nil {
		return fmt.Errorf("check bucket existence: %w", err)
	}
	if exists {
		return nil
	}

	if err := sc.client.MakeBucket(ctx, sc.bucket, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("create bucket %q: %w", sc.bucket, err)
	}

	log.Info().Str("bucket", sc.bucket).Msg("vault: created MinIO bucket")
	return nil
}

// Upload stores an object in MinIO.
// The objectKey should follow the pattern: {orgID}/{docType}/{uuid}.{ext}
func (sc *StorageClient) Upload(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	_, err := sc.client.PutObject(ctx, sc.bucket, objectKey, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("upload object %q: %w", objectKey, err)
	}
	return nil
}

// Download retrieves an object from MinIO as a readable stream.
// The caller is responsible for closing the returned ReadCloser.
func (sc *StorageClient) Download(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	obj, err := sc.client.GetObject(ctx, sc.bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("download object %q: %w", objectKey, err)
	}

	// Verify the object is accessible by reading its stat
	if _, err := obj.Stat(); err != nil {
		obj.Close()
		return nil, fmt.Errorf("stat object %q: %w", objectKey, err)
	}

	return obj, nil
}

// Delete removes an object from MinIO.
func (sc *StorageClient) Delete(ctx context.Context, objectKey string) error {
	err := sc.client.RemoveObject(ctx, sc.bucket, objectKey, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("delete object %q: %w", objectKey, err)
	}
	return nil
}

// GetPresignedURL generates a time-limited download URL for the given object.
func (sc *StorageClient) GetPresignedURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error) {
	reqParams := make(url.Values)
	presignedURL, err := sc.client.PresignedGetObject(ctx, sc.bucket, objectKey, expiry, reqParams)
	if err != nil {
		return "", fmt.Errorf("generate presigned URL for %q: %w", objectKey, err)
	}
	return presignedURL.String(), nil
}

// ObjectKey builds a standardized object key for a document.
// Format: {orgID}/{docType}/{fileUUID}.{ext}
func ObjectKey(orgID, docType, fileUUID, ext string) string {
	return fmt.Sprintf("%s/%s/%s.%s", orgID, docType, fileUUID, ext)
}
