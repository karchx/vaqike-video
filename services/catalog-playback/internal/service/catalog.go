package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/karchx/vaqike/services/catalog-playback/internal/storage"
	"github.com/karchx/vaqike/services/catalog-playback/internal/vaqikedb"
)

type CreateCatalogRequest struct {
	Title              string `json:"title"`
	Type               string `json:"type"`
	ThumbnailObjectKey string `json:"thumbnail_object_key"`
}

type CatalogResponse struct {
	ID                 string `json:"id"`
	Title              string `json:"title"`
	Type               string `json:"type"`
	ThumbnailObjectKey string `json:"thumbnail_object_key"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

type CatalogService struct {
	db      *vaqikedb.Queries
	storage *storage.MinioClient
	logger  *slog.Logger
}

func NewCatalogService(db *vaqikedb.Queries, storage *storage.MinioClient, logger *slog.Logger) *CatalogService {
	return &CatalogService{
		db:      db,
		storage: storage,
		logger:  logger,
	}
}

func (c *CatalogService) CreateCatalog(ctx context.Context, req *CreateCatalogRequest) (CatalogResponse, error) {
	catalog, err := c.db.CreateCatalog(ctx, vaqikedb.CreateCatalogParams{
		Title:              req.Title,
		Type:               req.Type,
		ThumbnailObjectKey: toPgText(req.ThumbnailObjectKey),
	})
	if err != nil {
		return CatalogResponse{}, err
	}
	return CatalogResponse{
		ID:                 catalog.ID.String(),
		Title:              catalog.Title,
		Type:               catalog.Type,
		ThumbnailObjectKey: catalog.ThumbnailObjectKey.String,
		CreatedAt:          catalog.CreatedAt.Time.Format(time.DateTime),
		UpdatedAt:          catalog.UpdatedAt.Time.Format(time.DateTime),
	}, nil
}

func (c *CatalogService) ListCatalog(ctx context.Context) ([]vaqikedb.Catalog, error) {
	return c.db.ListCatalog(ctx)
}
