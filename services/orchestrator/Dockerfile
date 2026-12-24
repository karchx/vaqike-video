# --- Stage 1: Builder ---
FROM golang:1.27-alpine AS builder

WORKDIR /workspace

COPY gen/go/go.mod gen/go/go.sum ./gen/go/
COPY services/orchestrator/go.mod services/orchestrator/go.sum ./services/orchestrator/

RUN GOWORK=off go -C services/orchestrator mod download

COPY gen/go ./gen/go
COPY services/orchestrator ./services/orchestrator

WORKDIR /workspace/services/orchestrator
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOWORK=off \
    go build -mod=readonly -ldflags="-s -w" -o /bin/orchestrator ./cmd/orchestrator

# --- Stage 2: Runtime ---
FROM alpine:3.24.4

RUN addgroup -g 10001 cetacean \
    && adduser -D -H -u 10001 -G cetacean -s /sbin/nologin bea \
    && mkdir -p /app \
    && chown -R bea:cetacean /app

RUN apk update 

USER bea

COPY --from=builder /bin/orchestrator /usr/local/bin/orchestrator

USER 10001:10001

EXPOSE 8080

WORKDIR /app

ENTRYPOINT ["/usr/local/bin/orchestrator"]
