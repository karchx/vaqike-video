package client

import (
	"context"
	"time"

	catalogv1 "github.com/karchx/vaqike/gen/go/vaqike/catalog/v1"
)

type CatalogClient struct {
	client catalogv1.CatalogServiceClient
}

func NewCatalogClient(client catalogv1.CatalogServiceClient) CatalogClient {
	return CatalogClient{client: client}
}

func (c CatalogClient) UpdateStatus(ctx context.Context, mediaUUID string, status catalogv1.MediaStatus) {
	c.client.UpdateMediaStatus(ctx, &catalogv1.UpdateMediaStatusRequest{
		Id:     mediaUUID,
		Status: status,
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
	}

	c.UpdateStatus(rpcCtx, mediaUUID, status)
}
