# --- Stage 1: Builder ---
FROM golang:1.27-alpine AS builder

WORKDIR /workspace

COPY gen/go/go.mod gen/go/go.sum ./gen/go/
COPY services/catalog-playback/go.mod services/catalog-playback/go.sum ./services/catalog-playback/

RUN GOWORK=off go -C services/catalog-playback mod download

COPY gen/go ./gen/go
COPY services/catalog-playback ./services/catalog-playback

WORKDIR /workspace/services/catalog-playback
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOWORK=off \
    go build -mod=readonly -ldflags="-s -w" -o /bin/catalog-server ./cmd/server

# --- Stage 2: Runtime ---
FROM alpine:3.24.4

RUN addgroup -g 10001 cetacean \
    && adduser -D -H -u 10001 -G cetacean -s /sbin/nologin bea \
    && mkdir -p /app \
    && chown -R bea:cetacean /app

RUN apk update 

USER bea

COPY --from=builder /bin/catalog-server /usr/local/bin/catalog-server

USER 10001:10001

EXPOSE 50051

WORKDIR /app

ENTRYPOINT ["/usr/local/bin/catalog-server"]
