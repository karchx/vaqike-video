ARG MIX_ENV="prod"

FROM elixir:1.18.4-alpine AS builder

RUN apk add --no-cache git build-base

WORKDIR /app

RUN mix local.hex --force && mix local.rebar --force

ARG MIX_ENV
ENV MIX_ENV=${MIX_ENV}

COPY mix.exs mix.lock ./
RUN mix deps.get --only prod

COPY . .
RUN mix compile

RUN mix assets.build
RUN mix assets.deploy

RUN mix release --overwrite

FROM alpine:latest

ARG MIX_ENV
ENV MIX_ENV=${MIX_ENV}

RUN apk add --no-cache \
    ncurses-libs \
    libstdc++ \
    libgcc

WORKDIR /app

COPY --from=builder /app/_build/"${MIX_ENV}"/rel/ui_live/  ./

EXPOSE 4000

# Run the application
CMD ["./bin/ui_live", "start"]

