package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/KhalidLam/demp-pvcp/internal/store"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) getResidences(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"test": "ok",
	})
}

func (h *Handler) getResidence(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_params", "id must be positive integer")
		return
	}

	residence, err := h.store.GetResidence(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "residence not found")
		return
	}

	if err != nil {
		log.Printf("get residence %d: %v", id, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Something went wrong")
		return
	}

	writeJSON(w, http.StatusOK, residence)

}
