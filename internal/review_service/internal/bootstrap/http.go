package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/api/http"
	"github.com/Memnik1/content_review_platform/internal/review_service/internal/service/review_service"
	"github.com/gorilla/mux"
)

func InitHTTPAPI(reviewService *review_service.ReviewService) *mux.Router {
	h := http.NewHTTPHandler(reviewService)
	r := mux.NewRouter()
	h.RegisterRoutes(r)
	return r
}
