package client

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	catalogv1 "github.com/karchx/vaqike/gen/go/vaqike/catalog/v1"
	"github.com/karchx/vaqike/services/orchestrator/internal/storage"
	"google.golang.org/protobuf/types/known/durationpb"
)

type CatalogClient struct {
	client  catalogv1.CatalogServiceClient
	storage *storage.MinioStorage
}

type TrancodeResult struct {
	DurationMs         string `json:"duration_ms"`
	ManifestObjectKey  string `json:"manifest_object_key"`
	ThumbnailObjectKey string `json:"thumbnail_object_key"`
}

func NewCatalogClient(storage *storage.MinioStorage, client catalogv1.CatalogServiceClient) CatalogClient {
	return CatalogClient{client: client, storage: storage}
}

func (c CatalogClient) UpdateStatus(ctx context.Context, mediaUUID string, status catalogv1.MediaStatus) {
	c.client.UpdateMediaStatus(ctx, &catalogv1.UpdateMediaStatusRequest{
		Id:     mediaUUID,
		Status: status,
	})
}

func (c CatalogClient) UpdateMetadata(ctx context.Context, mediaUUID string, metadata TrancodeResult) {
	var duration int64
	n, err := strconv.ParseInt(metadata.DurationMs, 10, 64)
	if err == nil {
		duration = n
	}
	c.client.UpdateMediaMetadata(ctx, &catalogv1.UpdateMediaMetadataRequest{
		Item: &catalogv1.MediaItem{
			Id:                 mediaUUID,
			ManifestObjectKey:  metadata.ManifestObjectKey,
			ThumbnailObjectKey: &metadata.ThumbnailObjectKey,
			Duration:           durationpb.New(time.Duration(duration)),
		},
	})
}

func (c CatalogClient) OnJobFinished(ctx context.Context, mediaUUID string, succeeded bool, errMsg string) {
	rpcCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var status catalogv1.MediaStatus

	if !succeeded {
		status = catalogv1.MediaStatus_MEDIA_STATUS_FAILED
	} else {
		status = catalogv1.MediaStatus_MEDIA_STATUS_READY
		var metadata TrancodeResult
		path := fmt.Sprintf("processed/%s/metadata.json", mediaUUID)
		err := c.storage.GetObject(ctx, path, &metadata)
		if err != nil {
			log.Printf("Error get metadata object %v\n", err)
		}
		c.UpdateMetadata(ctx, mediaUUID, metadata)
	}

	c.UpdateStatus(rpcCtx, mediaUUID, status)
}
