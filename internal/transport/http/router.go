package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func NewRouter(handler *Handler, logger *zap.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(LoggingMiddleware(logger))

	r.Post("/article", handler.CreateArticle)
	r.Get("/article/{id}", handler.GetArticle)

	return r
}
