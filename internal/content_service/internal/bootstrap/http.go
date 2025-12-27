package bootstrap

import (
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/api/http"
	"github.com/Memnik1/content_review_platform/internal/content_service/internal/service/content"
	"github.com/gorilla/mux"
)

func InitHTTPAPI(contentService *content.ContentService) *mux.Router {
	h := http.NewHTTPHandler(contentService)
	r := mux.NewRouter()
	h.RegisterRoutes(r)
	return r
}
