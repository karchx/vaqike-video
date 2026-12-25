package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	catalogv1 "github.com/karchx/vaqike/gen/go/vaqike/catalog/v1"
	"github.com/karchx/vaqike/services/catalog-playback/internal/storage"
	"github.com/karchx/vaqike/services/catalog-playback/internal/vaqikedb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CatalogService struct {
	catalogv1.UnimplementedCatalogServiceServer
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

func (s *CatalogService) CreateMediaItem(ctx context.Context, req *catalogv1.CreateMediaItemRequest) (*catalogv1.CreateMediaItemResponse, error) {
	title := strings.TrimSpace(req.GetTitle())
	if title == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}

	dbType, err := mediaTypeToDB(req.GetType())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	id, err := uuid.NewV7()
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to generate uuidv7", "err", err)
		return nil, status.Error(codes.Internal, "failed to generate media id")
	}

	row, err := s.db.CreateCatalog(ctx, vaqikedb.CreateCatalogParams{
		ID:     toPgUUID(id),
		Title:  title,
		Type:   dbType,
		Status: catalogv1.MediaStatus_MEDIA_STATUS_PENDING_UPLOAD.String(),
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to insert catalog item", "err", err)
		return nil, status.Error(codes.Internal, "failed to create media item")
	}

	// Generate presigned URL
	rawObjectKey := fmt.Sprintf("raw/%s/source", id.String())
	uploadURL, err := s.storage.GenerateUploadURL(ctx, rawObjectKey)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to presign upload url", "media_id", id.String(), "err", err)
		return nil, status.Error(codes.Internal, "failed to generate upload url")
	}

	return &catalogv1.CreateMediaItemResponse{
		Item:      mapCatalogToProto(row),
		UploadUrl: uploadURL,
	}, nil
}

func (s *CatalogService) GetMediaItem(ctx context.Context, req *catalogv1.GetMediaItemRequest) (*catalogv1.GetMediaItemResponse, error) {
	parsedID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid uuid format")
	}

	row, err := s.db.GetCatalog(ctx, toPgUUID(parsedID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "media item not found")
		}
		s.logger.ErrorContext(ctx, "failed to query media item", "media_id", parsedID.String(), "err", err)
		return nil, status.Error(codes.Internal, "failed to get media item")
	}

	return &catalogv1.GetMediaItemResponse{
		Item: mapCatalogToProto(row),
	}, nil
}

func (s *CatalogService) ListMediaItems(ctx context.Context, req *catalogv1.ListMediaItemsRequest) (*catalogv1.ListMediaItemsResponse, error) {
	items, err := s.db.ListCatalog(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed list items", "err", err)
		return nil, status.Error(codes.Internal, "failed list items")
	}
	return &catalogv1.ListMediaItemsResponse{
		Items: mapListCatalogToProto(items),
	}, nil
}

func (s *CatalogService) UpdateMediaMetadata(ctx context.Context, req *catalogv1.UpdateMediaMetadataRequest) (*catalogv1.UpdateMediaMetadataResponse, error) {
	parsedID, err := uuid.Parse(req.Item.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid uuid format")
	}
	pgId := toPgUUID(parsedID)

	row, err := s.db.GetCatalog(ctx, pgId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "media item not found")
		}
		s.logger.ErrorContext(ctx, "failed to query media item", "media_id", parsedID.String(), "err", err)
		return nil, status.Error(codes.Internal, "failed to get media item")
	}
	paramsUpdateCatalog := vaqikedb.UpdateCatalogParams{
		ID:                 pgId,
		Type:               row.Type,
		Title:              row.Title,
		ManifestObjectKey:  row.ManifestObjectKey,
		ThumbnailObjectKey: row.ThumbnailObjectKey,
		Duration:           row.Duration,
	}

	if req.Item.GetManifestObjectKey() != "" {
		paramsUpdateCatalog.ManifestObjectKey = toPgText(req.Item.GetManifestObjectKey())
	}

	if req.Item.GetThumbnailObjectKey() != "" {
		paramsUpdateCatalog.ThumbnailObjectKey = toPgText(*req.Item.ThumbnailObjectKey)
	}

	if req.Item.GetDuration() != nil {
		paramsUpdateCatalog.Duration = toPgInt8(req.Item.Duration.AsDuration().Milliseconds())
	}

	mediaItem, err := s.db.UpdateCatalog(ctx, paramsUpdateCatalog)

	if err != nil {
		s.logger.ErrorContext(ctx, "failed to update media item", "media_id", parsedID.String(), "err", err)
		return nil, status.Error(codes.Internal, "failed to update media item")
	}

	return &catalogv1.UpdateMediaMetadataResponse{
		Item: mapCatalogToProto(mediaItem),
	}, nil
}

func (s *CatalogService) UpdateMediaStatus(ctx context.Context, req *catalogv1.UpdateMediaStatusRequest) (*catalogv1.UpdateMediaStatusResponse, error) {
	parsedID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid uuid format")
	}
	if req.GetStatus() == catalogv1.MediaStatus_MEDIA_STATUS_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "status is required")
	}

	pgId := toPgUUID(parsedID)

	row, err := s.db.UpdateCatalogStatus(ctx, vaqikedb.UpdateCatalogStatusParams{
		ID:     pgId,
		Status: req.GetStatus().String(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "media item not found")
		}
		s.logger.ErrorContext(ctx, "failed to update media status", "media_id", parsedID.String(), "err", err)
		return nil, status.Error(codes.Internal, "failed to update status")
	}

	return &catalogv1.UpdateMediaStatusResponse{
		Item: mapCatalogToProto(row),
	}, nil
}

func mediaTypeToDB(mediaType catalogv1.MediaType) (string, error) {
	switch mediaType {
	case catalogv1.MediaType_MEDIA_TYPE_AUDIO, catalogv1.MediaType_MEDIA_TYPE_VIDEO:
		return mediaType.String(), nil
	default:
		return "", errors.New("type must be AUDIO or VIDEO")
	}
}

func mapCatalogToProto(row vaqikedb.Catalog) *catalogv1.MediaItem {
	idStr := uuid.UUID(row.ID.Bytes).String()

	return &catalogv1.MediaItem{
		Id:                idStr,
		Title:             row.Title,
		Type:              catalogv1.MediaType(catalogv1.MediaType_value[row.Type]),
		Status:            catalogv1.MediaStatus(catalogv1.MediaStatus_value[row.Status]),
		ArtistId:          "tbd-id",
		ArtistName:        "TBD",
		ManifestObjectKey: row.ManifestObjectKey.String,
		Duration:          durationpb.New(time.Duration(row.Duration.Int64) * time.Second),
		CreatedAt:         timestamppb.New(row.CreatedAt.Time),
		UpdatedAt:         timestamppb.New(row.UpdatedAt.Time),
	}
}

func mapListCatalogToProto(items []vaqikedb.Catalog) []*catalogv1.MediaItem {
	result := make([]*catalogv1.MediaItem, 0, len(items))
	for _, row := range items {
		result = append(result, mapCatalogToProto(row))
	}

	return result
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: id,
		Valid: true,
	}
}

func toPgText(value string) pgtype.Text {
	return pgtype.Text{
		String: value,
		Valid:  true,
	}
}

func toPgInt8(value int64) pgtype.Int8 {
	return pgtype.Int8{
		Int64: value,
		Valid: true,
	}
}
