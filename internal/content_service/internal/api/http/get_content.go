package http

import (
	"github.com/gorilla/mux"
	"net/http"
)

func (h *HTTPHandler) GetContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	content, err := h.service.GetContent(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, content)
}
