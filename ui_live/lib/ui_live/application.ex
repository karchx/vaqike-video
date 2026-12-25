defmodule UiLive.Application do
  use Application

  @impl true
  def start(_type, _args) do
    children = [
      UiLiveWeb.Telemetry,
      {DNSCluster, query: Application.get_env(:ui_live, :dns_cluster_query) || :ignore},
      {Phoenix.PubSub, name: UiLive.PubSub},
      {UiLive.Catalog.Client, target: System.get_env("CATALOG_GRPC_ADDR", "localhost:50051")},
      UiLiveWeb.Endpoint
    ]

    # See https://elixir.hexdocs.pm/Supervisor.html
    # for other strategies and supported options
    opts = [strategy: :one_for_one, name: UiLive.Supervisor]
    Supervisor.start_link(children, opts)
  end

  # Tell Phoenix to update the endpoint configuration
  # whenever the application is updated.
  @impl true
  def config_change(changed, _new, removed) do
    UiLiveWeb.Endpoint.config_change(changed, removed)
    :ok
  end
end
