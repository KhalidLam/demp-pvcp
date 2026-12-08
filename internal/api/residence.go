package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/KhalidLam/demp-pvcp/internal/model"
	"github.com/KhalidLam/demp-pvcp/internal/store"
	"github.com/go-chi/chi/v5"
)

type pagination struct {
	Page       int `json:"page"`
	Size       int `json:"size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

type listResidencesResponse struct {
	Data       []model.ResidenceCard `json:"data"`
	Pagination pagination            `json:"pagination"`
}

// listResidences handles GET /api/v1/residences: search, filters, sort, pagination.
func (h *Handler) listResidences(w http.ResponseWriter, r *http.Request) {
	params, err := parseListParams(r.URL.Query())
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_params", err.Error())
		return
	}

	items, total, err := h.store.ListResidences(r.Context(), params)
	if err != nil {
		log.Printf("list residences %+v: %v", params, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "something went wrong")
		return
	}

	writeJSON(w, http.StatusOK, listResidencesResponse{
		Data: items,
		Pagination: pagination{
			Page:       params.Page,
			Size:       params.Size,
			TotalItems: total,
			TotalPages: (total + params.Size - 1) / params.Size, // rounded up
		},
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
