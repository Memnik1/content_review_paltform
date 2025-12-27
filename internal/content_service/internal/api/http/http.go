package http

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/domain"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/service/content"
	"github.com/gorilla/mux"
	"net/http"
)

type contentService interface {
	CreateContent(ctx context.Context, authorID, title, body string) (*domain.Content, error)
	GetContent(ctx context.Context, id string) (*domain.Content, error)
	UpdateStatus(ctx context.Context, id string, status domain.ContentStatus) error
	ListContents(ctx context.Context, limit, offset uint64) ([]*domain.Content, error)
}

type HTTPHandler struct {
	service contentService
}

func NewHTTPHandler(service *content.ContentService) *HTTPHandler {
	return &HTTPHandler{service: service}
}

func (h *HTTPHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/content", h.CreateContent).Methods("POST")
	r.HandleFunc("/content/{id}", h.GetContent).Methods("GET")
	r.HandleFunc("/content/{id}/status", h.UpdateStatus).Methods("PATCH")
	r.HandleFunc("/content", h.ListContents).Methods("GET")
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
