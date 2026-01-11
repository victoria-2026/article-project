package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(handler *Handler) http.Handler {
	r := chi.NewRouter()

	r.Post("/article", handler.CreateArticle)
	r.Get("/article/{id}", handler.GetArticle)

	return r
}
