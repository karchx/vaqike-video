package webhook

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	catalogv1 "github.com/karchx/vaqike/gen/go/vaqike/catalog/v1"
	"github.com/karchx/vaqike/services/orchestrator/internal/client"
	"github.com/karchx/vaqike/services/orchestrator/internal/k9s"
)

type MinioResponse struct {
	EventName string `json:"EventName"`
	Key       string `json:"Key"`
}

type WebHookMinio struct {
	jobBuilder      *k9s.JobBuilder
	imageTranscoder string
	storageCloudUrl string
	catalogRepo     client.CatalogRepository
}

func extractMediaUUID(key string) (string, error) {
	rest, ok := strings.CutPrefix(key, "media/raw/")
	if !ok {
		return "", errors.New("Invalid prefix")
	}

	id, suffix, ok := strings.Cut(rest, "/")
	if !ok || suffix != "source" || id == "" {
		return "", errors.New("Invalid format")
	}
	return id, nil
}

func New(jobBuilder *k9s.JobBuilder, catalogRepo client.CatalogRepository, imageTranscoder, storageCloudUrl string) WebHookMinio {
	return WebHookMinio{
		jobBuilder:      jobBuilder,
		imageTranscoder: imageTranscoder,
		storageCloudUrl: storageCloudUrl,
		catalogRepo:     catalogRepo,
	}
}

func (wmini WebHookMinio) HandlerHook(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var t MinioResponse
	ctx := r.Context()

	err := json.NewDecoder(r.Body).Decode(&t)
	if errors.Is(err, io.EOF) {
		w.WriteHeader(http.StatusOK)
		return
	}
	if err != nil {
		log.Printf("invalid webhook payload: %v\n", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	uuid, err := extractMediaUUID(t.Key)
	if err != nil {
		log.Printf("Failed get uuid: %v\n", err)
	}
	urlInput := fmt.Sprintf("%s/%s", wmini.storageCloudUrl, t.Key)
	args := []string{
		"--input", urlInput,
		"--output", "/out",
		"--uuid", uuid,
	}

	log.Printf("New event %s\n", uuid)

	_, err = wmini.jobBuilder.LaunchTranscodeJob(ctx, wmini.imageTranscoder, "vaqike", uuid, args)
	if err != nil {
		log.Printf("Error launch job: %v\n", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		wmini.catalogRepo.UpdateStatus(ctx, uuid, catalogv1.MediaStatus_MEDIA_STATUS_FAILED)
		return
	}

	wmini.catalogRepo.UpdateStatus(ctx, uuid, catalogv1.MediaStatus_MEDIA_STATUS_PROCESSING)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}
