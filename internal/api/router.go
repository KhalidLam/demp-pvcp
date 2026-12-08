package api

import (
	"net/http"

	"github.com/KhalidLam/demp-pvcp/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	store *store.Store
}

func NewRouter(st *store.Store) http.Handler {
	h := &Handler{store: st}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", h.healthHandler)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/residences", h.listResidences)
		r.Get("/residences/{id}", h.getResidence)

		r.Post("/residences", h.createResidence)
		r.Patch("/residences/{id}", h.updateResidence)
	})

	return r
}
