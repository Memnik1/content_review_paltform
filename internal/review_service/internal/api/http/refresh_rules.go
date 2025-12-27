package http

import "net/http"

func (h *HTTPHandler) RefreshRules(w http.ResponseWriter, r *http.Request) {
	if err := h.service.RefreshBannedWords(r.Context()); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "rules refreshed"})
}
