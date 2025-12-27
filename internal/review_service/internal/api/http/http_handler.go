package http

import (
	"context"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/domain"
	"github.com/gorilla/mux"
	"net/http"
)

type reviewService interface {
	ReviewContent(ctx context.Context, content *domain.ContentData) (*domain.Review, error)
	GetReview(ctx context.Context, contentID string) (*domain.Review, error)
	RefreshBannedWords(ctx context.Context) error
	ListReviews(ctx context.Context, limit, offset int) ([]*domain.Review, error)
}

type HTTPHandler struct {
	service reviewService
}

func NewHTTPHandler(service reviewService) *HTTPHandler {
	return &HTTPHandler{service: service}
}

func (h *HTTPHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/review/{content_id}", h.GetReview).Methods("GET")
	r.HandleFunc("/reviews", h.ListReviews).Methods("GET")
	r.HandleFunc("/rules/refresh", h.RefreshRules).Methods("POST")
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
