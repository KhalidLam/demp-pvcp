package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/KhalidLam/demp-pvcp/internal/model"
	"github.com/KhalidLam/demp-pvcp/internal/store"
	"github.com/go-chi/chi/v5"
)

// parseID reads the {id} URL parameter. It writes the 400 itself and
// returns ok = false when the id is not a positive integer.
func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid_params", "id must be a positive integer")
		return 0, false
	}
	return id, true
}

// createResidence handles POST /api/v1/residences: a residence with its accommodations and photos.
func (h *Handler) createResidence(w http.ResponseWriter, r *http.Request) {
	var in model.ResidenceInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "body is not valid JSON")
		return
	}
	// The only rule the database does not have: NOT NULL accepts "".
	if in.Name == "" || in.Destination == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "name and destination are required")
		return
	}

	id, err := h.store.CreateResidence(r.Context(), in)
	if err != nil {
		writeWriteError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/v1/residences/%d", id))
	h.writeResidence(w, r, id, http.StatusCreated)
}

// updateResidence handles PATCH /api/v1/residences/{id}: only the sent fields change.
func (h *Handler) updateResidence(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in model.ResidencePatch
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "body is not valid JSON")
		return
	}
	if (in.Name != nil && *in.Name == "") || (in.Destination != nil && *in.Destination == "") {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "name and destination cannot be empty")
		return
	}

	if err := h.store.UpdateResidence(r.Context(), id, in); err != nil {
		writeWriteError(w, err)
		return
	}
	h.writeResidence(w, r, id, http.StatusOK)
}

// writeResidence answers with the product page read back from the database,
// so the client sees exactly what was saved.
func (h *Handler) writeResidence(w http.ResponseWriter, r *http.Request, id int64, status int) {
	residence, err := h.store.GetResidence(r.Context(), id)
	if err != nil {
		writeWriteError(w, err)
		return
	}
	writeJSON(w, status, residence)
}

func writeWriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "residence not found")
	case errors.Is(err, store.ErrInvalidValues):
		writeError(w, http.StatusUnprocessableEntity, "validation_error", err.Error())
	default:
		log.Printf("write residence: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "something went wrong")
	}
}
