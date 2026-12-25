defmodule UiLiveWeb.PlayerLive do
  use UiLiveWeb, :live_view
  alias UiLive.Catalog.Client

  defp minio_base_url do
    host = 
      System.get_env("MINIO_ENDPOINT", "localhost")
      |> String.trim()
      |> String.trim_trailing("/")
    
    "http://#{host}/media"
  end

  @impl true
  def mount(_params, _session, socket) do
    case Client.list_items(%{page_size: 10, type_filter: :MEDIA_TYPE_VIDEO}) do
      {:ok, %{items: items, next_page_token: next_token}} ->

        {:ok,
         assign(socket,
          videos: items,
          next_page_token: next_token,
          active_video: List.first(items),
          error: nil
         )}

      {:error, _reason} ->
        {:ok, assign(socket, videos: [], active_video: nil, error: "CatalogService no disponible")}
    end
  end

  @impl true
  def handle_event("select_video", %{"id" => id}, socket) do
    case Enum.find(socket.assigns.videos, &(&1.id == id)) do
      nil -> {:noreply, socket}
      item -> {:noreply, assign(socket, active_video: item)}
    end
  end

  defp format_duration(nil), do: "0:00"
  defp format_duration(%{seconds: total_seconds}) do
    minutes = div(total_seconds, 60)
    rem_seconds = String.pad_leading("#{rem(total_seconds, 60)}", 2, "0")
    "#{minutes}:#{rem_seconds}"
  end

  defp manifest_url(nil), do: nil
  defp manifest_url(item), do: "#{minio_base_url()}/#{item.manifest_object_key}"
end
