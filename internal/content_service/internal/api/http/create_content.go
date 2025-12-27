package http

import (
	"encoding/json"
	"net/http"
)

type CreateContentRequest struct {
	AuthorID string `json:"author_id" validate:"required"`
	Title    string `json:"title" validate:"required,min=1,max=200"`
	Body     string `json:"body" validate:"required,min=10"`
}

func (h *HTTPHandler) CreateContent(w http.ResponseWriter, r *http.Request) {
	var request CreateContentRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	content, err := h.service.CreateContent(r.Context(), request.AuthorID, request.Title, request.Body)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, content)
}
