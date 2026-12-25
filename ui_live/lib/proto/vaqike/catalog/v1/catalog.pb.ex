defmodule Vaqike.Catalog.V1.MediaType do
  @moduledoc false

  use Protobuf,
    enum: true,
    full_name: "vaqike.catalog.v1.MediaType",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :MEDIA_TYPE_UNSPECIFIED, 0
  field :MEDIA_TYPE_AUDIO, 1
  field :MEDIA_TYPE_VIDEO, 2
end

defmodule Vaqike.Catalog.V1.MediaStatus do
  @moduledoc false

  use Protobuf,
    enum: true,
    full_name: "vaqike.catalog.v1.MediaStatus",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :MEDIA_STATUS_UNSPECIFIED, 0
  field :MEDIA_STATUS_PENDING_UPLOAD, 1
  field :MEDIA_STATUS_PROCESSING, 2
  field :MEDIA_STATUS_READY, 3
  field :MEDIA_STATUS_FAILED, 4
end

defmodule Vaqike.Catalog.V1.MediaItem do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.MediaItem",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :id, 1, type: :string
  field :title, 2, type: :string
  field :type, 3, type: Vaqike.Catalog.V1.MediaType, enum: true
  field :status, 4, type: Vaqike.Catalog.V1.MediaStatus, enum: true
  field :artist_id, 5, type: :string, json_name: "artistId"
  field :artist_name, 6, type: :string, json_name: "artistName"
  field :album_id, 7, proto3_optional: true, type: :string, json_name: "albumId"
  field :album_title, 8, proto3_optional: true, type: :string, json_name: "albumTitle"
  field :categories, 9, repeated: true, type: :string
  field :duration, 10, type: Google.Protobuf.Duration
  field :manifest_object_key, 11, type: :string, json_name: "manifestObjectKey"

  field :thumbnail_object_key, 12,
    proto3_optional: true,
    type: :string,
    json_name: "thumbnailObjectKey"

  field :created_at, 13, type: Google.Protobuf.Timestamp, json_name: "createdAt"
  field :updated_at, 14, type: Google.Protobuf.Timestamp, json_name: "updatedAt"
  field :error_message, 15, proto3_optional: true, type: :string, json_name: "errorMessage"
end

defmodule Vaqike.Catalog.V1.CreateMediaItemRequest do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.CreateMediaItemRequest",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :title, 1, type: :string
  field :type, 2, type: Vaqike.Catalog.V1.MediaType, enum: true
  field :artist_id, 3, type: :string, json_name: "artistId"
  field :artist_name, 4, type: :string, json_name: "artistName"
  field :album_id, 5, proto3_optional: true, type: :string, json_name: "albumId"
  field :album_title, 6, proto3_optional: true, type: :string, json_name: "albumTitle"
  field :categories, 7, repeated: true, type: :string
  field :content_type, 8, type: :string, json_name: "contentType"
end

defmodule Vaqike.Catalog.V1.CreateMediaItemResponse do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.CreateMediaItemResponse",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :item, 1, type: Vaqike.Catalog.V1.MediaItem
  field :upload_url, 2, type: :string, json_name: "uploadUrl"
end

defmodule Vaqike.Catalog.V1.GetMediaItemRequest do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.GetMediaItemRequest",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :id, 1, type: :string
end

defmodule Vaqike.Catalog.V1.GetMediaItemResponse do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.GetMediaItemResponse",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :item, 1, type: Vaqike.Catalog.V1.MediaItem
end

defmodule Vaqike.Catalog.V1.ListMediaItemsRequest do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.ListMediaItemsRequest",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :page_size, 1, type: :int32, json_name: "pageSize"
  field :page_token, 2, type: :string, json_name: "pageToken"

  field :type_filter, 3,
    proto3_optional: true,
    type: Vaqike.Catalog.V1.MediaType,
    json_name: "typeFilter",
    enum: true

  field :category_filter, 4, proto3_optional: true, type: :string, json_name: "categoryFilter"
  field :artist_id_filter, 5, proto3_optional: true, type: :string, json_name: "artistIdFilter"
end

defmodule Vaqike.Catalog.V1.ListMediaItemsResponse do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.ListMediaItemsResponse",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :items, 1, repeated: true, type: Vaqike.Catalog.V1.MediaItem
  field :next_page_token, 2, type: :string, json_name: "nextPageToken"
end

defmodule Vaqike.Catalog.V1.UpdateMediaStatusRequest do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.UpdateMediaStatusRequest",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :id, 1, type: :string
  field :status, 2, type: Vaqike.Catalog.V1.MediaStatus, enum: true
  field :duration, 3, type: Google.Protobuf.Duration
  field :manifest_object_key, 4, type: :string, json_name: "manifestObjectKey"

  field :thumbnail_object_key, 5,
    proto3_optional: true,
    type: :string,
    json_name: "thumbnailObjectKey"

  field :error_message, 6, proto3_optional: true, type: :string, json_name: "errorMessage"
end

defmodule Vaqike.Catalog.V1.UpdateMediaStatusResponse do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.UpdateMediaStatusResponse",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :item, 1, type: Vaqike.Catalog.V1.MediaItem
end

defmodule Vaqike.Catalog.V1.UpdateMediaMetadataRequest do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.UpdateMediaMetadataRequest",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :item, 1, type: Vaqike.Catalog.V1.MediaItem
  field :update_mask, 2, type: Google.Protobuf.FieldMask, json_name: "updateMask"
end

defmodule Vaqike.Catalog.V1.UpdateMediaMetadataResponse do
  @moduledoc false

  use Protobuf,
    full_name: "vaqike.catalog.v1.UpdateMediaMetadataResponse",
    protoc_gen_elixir_version: "0.17.1",
    syntax: :proto3

  field :item, 1, type: Vaqike.Catalog.V1.MediaItem
end

defmodule Vaqike.Catalog.V1.CatalogService.Service do
  @moduledoc false

  use GRPC.Service, name: "vaqike.catalog.v1.CatalogService", protoc_gen_elixir_version: "0.17.1"

  rpc :CreateMediaItem,
      Vaqike.Catalog.V1.CreateMediaItemRequest,
      Vaqike.Catalog.V1.CreateMediaItemResponse

  rpc :GetMediaItem, Vaqike.Catalog.V1.GetMediaItemRequest, Vaqike.Catalog.V1.GetMediaItemResponse

  rpc :ListMediaItems,
      Vaqike.Catalog.V1.ListMediaItemsRequest,
      Vaqike.Catalog.V1.ListMediaItemsResponse

  rpc :UpdateMediaMetadata,
      Vaqike.Catalog.V1.UpdateMediaMetadataRequest,
      Vaqike.Catalog.V1.UpdateMediaMetadataResponse

  rpc :UpdateMediaStatus,
      Vaqike.Catalog.V1.UpdateMediaStatusRequest,
      Vaqike.Catalog.V1.UpdateMediaStatusResponse
end

defmodule Vaqike.Catalog.V1.CatalogService.Stub do
  @moduledoc false

  use GRPC.Stub, service: Vaqike.Catalog.V1.CatalogService.Service
end
