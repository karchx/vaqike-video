# --- Stage 1: Builder ---
FROM golang:1.27-alpine AS builder

WORKDIR /workspace

COPY go.work go.work.sum ./
COPY gen/go/go.mod gen/go/go.sum ./gen/go/
COPY services/catalog-playback/go.mod services/catalog-playback/go.sum ./services/catalog-playback/

RUN go work sync && cd services/catalog-playback && go mod download

COPY gen/go ./gen/go
COPY services/catalog-playback ./services/catalog-playback

WORKDIR /workspace/services/catalog-playback
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /bin/catalog-server ./cmd/server

# --- Stage 2: Runtime ---
FROM alpine:3.24.4

RUN addgroup -S cetacean && adduser -S bea -G cetacean

RUN apk update 

USER bea

COPY --from=builder /bin/catalog-server /catalog-server

EXPOSE 50051 8080

ENTRYPOINT ["/catalog-server"]
