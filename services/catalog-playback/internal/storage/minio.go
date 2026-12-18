package storage

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioClient struct {
	bucketName string
	client     *minio.Client
}

func NewMinio(endpoint, accessKey, secretKey string, useSSL bool) (*MinioClient, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("Error init minio client %w", err)
	}
	return &MinioClient{
		client:     client,
		bucketName: "media",
	}, nil
}

func (m *MinioClient) GenerateUploadURL(ctx context.Context, objectKey string) (string, error) {
	u, err := m.client.PresignedPutObject(ctx, m.bucketName, objectKey, 15*time.Minute)
	if err != nil {
		return "", fmt.Errorf("presigned put %q: %w", objectKey, err)
	}
	return u.String(), nil
	// policy := minio.NewPostPolicy()
	// _ = policy.SetBucket(m.BucketName)
	// _ = policy.SetKey(objectKey)
	// _ = policy.SetExpires(time.Now().UTC().Add(15 * time.Minute))
	// _ = policy.SetContentType(contentType)

	// url, formData, err := m.Client.PresignedPostPolicy(ctx, policy)
	// return url.String(), formData, err
}

func (m *MinioClient) GenerateDownloadURL(ctx context.Context, objectKey string) (string, error) {
	url, err := m.client.PresignedGetObject(ctx, m.bucketName, objectKey, 15*time.Minute, url.Values{})
	if err != nil {
		return "", fmt.Errorf("presigned get %q, %w", objectKey, err)
	}
	return url.String(), nil
}
