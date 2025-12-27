package http

import (
	"github.com/gorilla/mux"
	"net/http"
)

func (h *HTTPHandler) GetReview(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentID := vars["content_id"]
	review, err := h.service.GetReview(r.Context(), contentID)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, review)
}
