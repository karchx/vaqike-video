defmodule UiLive.Catalog.Client do
  use GenServer
  require Logger

  alias Vaqike.Catalog.V1.{
    CatalogService.Stub,
    ListMediaItemsRequest,
  }

  @reconnect_delay 3_000

  def start_link(opts) do
    GenServer.start_link(__MODULE__, opts, name: __MODULE__)
  end

  @spec list_items(map()) :: {:ok, Vaqike.Catalog.V1.ListMediaItemsResponse.t()} | {:error, any()}
  def list_items(params \\ %{}) do
    case get_channel() do
      {:ok, channel} ->
        request = %ListMediaItemsRequest{
          page_size: Map.get(params, :page_size, 20),
          page_token: Map.get(params, :page_token, ""),
          type_filter: Map.get(params, :type_filter),
          category_filter: Map.get(params, :category_filter),
          artist_id_filter: Map.get(params, :artist_id_filter)
        }

        Stub.list_media_items(channel, request, timeout: 5_000)

      {:error, _} = err ->
        err
    end
  end

  defp get_channel do
    GenServer.call(__MODULE__, :get_channel)
  end

  @impl true
  def init(opts) do
    target = Keyword.fetch!(opts, :target)
    send(self(), :connect)
    {:ok, %{target: target, channel: nil}}
  end

  @impl true
  def handle_call(:get_channel, _from, %{channel: nil} = state) do
    {:reply, {:error, :not_connected}, state}
  end

  def handle_call(:get_channel, _from, %{channel: channel} = state) do
    {:reply, {:ok, channel}, state}
  end

  @impl true
  def handle_info(:connect, %{target: target} = state) do
    case GRPC.Stub.connect(target) do
      {:ok, channel} ->
        Logger.info("Connect to CatalogService GRPC in #{target}")
        {:noreply, %{state | channel: channel}}

      {:error, reason} ->
        Logger.error("Failet to connect GRPC (#{target}): #{inspect(reason)}, Retry...")
        Process.send_after(self(), :connect, @reconnect_delay)
        {:noreply, %{state | channel: nil}}
    end
  end

  def handle_info({:gun_down, _pid, _protocol, reason, _killed_streams}, state) do
    Logger.warning("Down GRPC connection: #{inspect(reason)}, Retry...")
    send(self(), :connect)
    {:noreply, %{state | channel: nil}}
  end

  def handle_info(_msg, state), do: {:noreply, state}
end
