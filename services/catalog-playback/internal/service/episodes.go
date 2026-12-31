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

type EpisodesService struct {
	catalogv1.UnimplementedCatalogServiceServer
	db      *vaqikedb.Queries
	storage *storage.MinioClient
	logger  *slog.Logger
}

func NewEpisodesService(db *vaqikedb.Queries, storage *storage.MinioClient, logger *slog.Logger) *EpisodesService {
	return &EpisodesService{
		db:      db,
		storage: storage,
		logger:  logger,
	}
}

func (s *EpisodesService) CreateMediaItem(ctx context.Context, req *catalogv1.CreateMediaItemRequest) (*catalogv1.CreateMediaItemResponse, error) {
	title := strings.TrimSpace(req.GetTitle())
	if title == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}

	catalogid, err := uuid.Parse(req.GetCatalogId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	id, err := uuid.NewV7()
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to generate uuidv7", "err", err)
		return nil, status.Error(codes.Internal, "failed to generate media id")
	}

	row, err := s.db.CreateEpisode(ctx, vaqikedb.CreateEpisodeParams{
		ID:        toPgUUID(id),
		Title:     title,
		CatalogID: toPgUUID(catalogid),
		Status:    catalogv1.MediaStatus_MEDIA_STATUS_PENDING_UPLOAD.String(),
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
		Item:      mapEpisodesToProto(row),
		UploadUrl: uploadURL,
	}, nil
}

func (s *EpisodesService) GetMediaItem(ctx context.Context, req *catalogv1.GetMediaItemRequest) (*catalogv1.GetMediaItemResponse, error) {
	parsedID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid uuid format")
	}

	row, err := s.db.GetEpisode(ctx, toPgUUID(parsedID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "media item not found")
		}
		s.logger.ErrorContext(ctx, "failed to query media item", "media_id", parsedID.String(), "err", err)
		return nil, status.Error(codes.Internal, "failed to get media item")
	}

	return &catalogv1.GetMediaItemResponse{
		Item: mapEpisodesToProto(row),
	}, nil
}

func (s *EpisodesService) ListMediaItems(ctx context.Context, req *catalogv1.ListMediaItemsRequest) (*catalogv1.ListMediaItemsResponse, error) {
	catalogid, err := uuid.Parse(req.GetCatalogId())
	items, err := s.db.ListEpisode(ctx, toPgUUID(catalogid))
	if err != nil {
		s.logger.ErrorContext(ctx, "failed list items", "err", err)
		return nil, status.Error(codes.Internal, "failed list items")
	}
	return &catalogv1.ListMediaItemsResponse{
		Items: mapListEpisodesToProto(items),
	}, nil
}

func (s *EpisodesService) UpdateMediaMetadata(ctx context.Context, req *catalogv1.UpdateMediaMetadataRequest) (*catalogv1.UpdateMediaMetadataResponse, error) {
	parsedID, err := uuid.Parse(req.Item.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid uuid format")
	}
	pgId := toPgUUID(parsedID)

	catalogid, err := uuid.Parse(req.Item.GetCatalogId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	row, err := s.db.GetEpisode(ctx, pgId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "media item not found")
		}
		s.logger.ErrorContext(ctx, "failed to query media item", "media_id", parsedID.String(), "err", err)
		return nil, status.Error(codes.Internal, "failed to get media item")
	}
	paramsUpdateEpisodes := vaqikedb.UpdateEpisodeParams{
		ID:                pgId,
		CatalogID:         toPgUUID(catalogid),
		Title:             row.Title,
		ManifestObjectKey: row.ManifestObjectKey,
		Duration:          row.Duration,
	}

	if req.Item.GetManifestObjectKey() != "" {
		paramsUpdateEpisodes.ManifestObjectKey = toPgText(req.Item.GetManifestObjectKey())
	}

	if req.Item.GetCatalogId() != "" {
		paramsUpdateEpisodes.CatalogID = toPgUUID(catalogid)
	}

	if req.Item.GetDuration() != nil {
		paramsUpdateEpisodes.Duration = toPgInt8(req.Item.Duration.AsDuration().Milliseconds())
	}

	mediaItem, err := s.db.UpdateEpisode(ctx, paramsUpdateEpisodes)

	if err != nil {
		s.logger.ErrorContext(ctx, "failed to update media item", "media_id", parsedID.String(), "err", err)
		return nil, status.Error(codes.Internal, "failed to update media item")
	}

	return &catalogv1.UpdateMediaMetadataResponse{
		Item: mapEpisodesToProto(mediaItem),
	}, nil
}

func (s *EpisodesService) UpdateMediaStatus(ctx context.Context, req *catalogv1.UpdateMediaStatusRequest) (*catalogv1.UpdateMediaStatusResponse, error) {
	parsedID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid uuid format")
	}
	if req.GetStatus() == catalogv1.MediaStatus_MEDIA_STATUS_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "status is required")
	}

	pgId := toPgUUID(parsedID)

	row, err := s.db.UpdateEpisodeStatus(ctx, vaqikedb.UpdateEpisodeStatusParams{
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
		Item: mapEpisodesToProto(row),
	}, nil
}

// func mediaTypeToDB(mediaType catalogv1.MediaType) (string, error) {
// 	switch mediaType {
// 	case catalogv1.MediaType_MEDIA_TYPE_AUDIO, catalogv1.MediaType_MEDIA_TYPE_VIDEO:
// 		return mediaType.String(), nil
// 	default:
// 		return "", errors.New("type must be AUDIO or VIDEO")
// 	}
// }

func mapEpisodesToProto(row vaqikedb.Episode) *catalogv1.MediaItem {
	idStr := uuid.UUID(row.ID.Bytes).String()

	return &catalogv1.MediaItem{
		Id:                idStr,
		Title:             row.Title,
		Status:            catalogv1.MediaStatus(catalogv1.MediaStatus_value[row.Status]),
		CatalogId:         row.CatalogID.String(),
		ArtistId:          "tbd-id",
		ArtistName:        "TBD",
		ManifestObjectKey: row.ManifestObjectKey.String,
		Duration:          durationpb.New(time.Duration(row.Duration.Int64) * time.Second),
		CreatedAt:         timestamppb.New(row.CreatedAt.Time),
		UpdatedAt:         timestamppb.New(row.UpdatedAt.Time),
	}
}

func mapListEpisodesToProto(items []vaqikedb.Episode) []*catalogv1.MediaItem {
	result := make([]*catalogv1.MediaItem, 0, len(items))
	for _, row := range items {
		result = append(result, mapEpisodesToProto(row))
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
