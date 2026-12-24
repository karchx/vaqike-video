package client

import (
	"context"

	catalogv1 "github.com/karchx/vaqike/gen/go/vaqike/catalog/v1"
)

type CatalogRepository interface {
	UpdateStatus(ctx context.Context, mediaUUID string, status catalogv1.MediaStatus)
}
