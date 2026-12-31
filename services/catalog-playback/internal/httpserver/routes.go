package httpserver

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/karchx/vaqike/services/catalog-playback/internal/service"
)

type Response struct {
	Message string  `json:"message"`
	Error   *string `json:"error,omitempty"` // omitempty oculta el campo si está vacío ""
	Data    any     `json:"data,omitempty"`
	Status  int     `json:"status"`
}

type Handlers struct {
	catalogService *service.CatalogService
}

func NewHandlers(catalogService *service.CatalogService) *Handlers {
	return &Handlers{
		catalogService: catalogService,
	}
}

func (h *Handlers) RegisterRoutes(r *chi.Mux) {
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(12 * time.Second))

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("alive"))
		})

		r.Post("/catalog", h.handleCreateCatalog)
	})

}

func (h *Handlers) handleCreateCatalog(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	ctx := r.Context()

	var payload service.CreateCatalogRequest

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.writeJSON(w, http.StatusBadRequest, Response{
			Message: "Invalid body",
			Error:   new(err.Error()),
			Status:  http.StatusBadRequest,
		})
		return
	}

	catalog, err := h.catalogService.CreateCatalog(ctx, &payload)
	if err != nil {
		h.writeJSON(w, http.StatusInternalServerError, Response{
			Message: "Error create catalog",
			Error:   new(err.Error()),
			Status:  http.StatusInternalServerError,
		})
		return
	}

	h.writeJSON(w, http.StatusOK, Response{
		Message: "Catalog create success",
		Error:   nil,
		Data:    catalog,
		Status:  http.StatusOK,
	})
}

func (h *Handlers) writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
