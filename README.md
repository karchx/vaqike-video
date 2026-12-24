# Vaqike

```
[Cliente] 
   │ 1. gRPC CreateMediaItem
   ▼
[catalog-playback] ──► (Postgres: PENDING_UPLOAD)
   │ 2. Retorna Presigned URL (raw/<uuid>/source)
   ▼
[Cliente] ──(HTTP PUT)──► [MinIO]
                             │ 3. Bucket Notification (s3:ObjectCreated:Put)
                             ▼
                     [transcode-orchestrator] (Go HTTP + gRPC Client)
                             │ 4. Actualiza estado a PROCESSING (gRPC)
                             │ 5. Crea K8s Job vía client-go (usa ServiceAccount)
                             ▼
                     [Job: transcoder-<uuid>] (Binario C++ en contenedor)
                             │ 6. Descarga de MinIO -> Transcodifica (HLS/DASH) -> Sube a processed/<uuid>/
                             │ 7. Notifica finalización (Sidecar o gRPC/HTTP al terminar)
                             ▼
                     [catalog-playback] ──► (Postgres: READY)
```
