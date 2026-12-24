package storage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioStorage struct {
	bucketName string
	client     *minio.Client
}

func NewMinioStorage(endpoint, accessKey, secretKey string, useSSl bool) (*MinioStorage, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSl,
	})

	if err != nil {
		return nil, fmt.Errorf("Error init minio client %w", err)
	}

	return &MinioStorage{
		client:     client,
		bucketName: "media",
	}, nil
}

func (m MinioStorage) GetObject(ctx context.Context, path string, data any) error {
	obj, err := m.client.GetObject(ctx, m.bucketName, path, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("Error get object minio %w", err)
	}
	defer obj.Close()

	if _, err := obj.Stat(); err != nil {
		return fmt.Errorf("Error stat object %w", err)
	}

	if err := json.NewDecoder(obj).Decode(&data); err != nil {
		return fmt.Errorf("Error decode json data %w", err)
	}

	return nil
}
