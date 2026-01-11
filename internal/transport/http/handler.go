package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/victoria-2026/article-project/internal/repository"
	"github.com/victoria-2026/article-project/internal/usecase"
)

type Handler struct {
	uc *usecase.ArticleUseCase
}

func NewHandler(uc *usecase.ArticleUseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	var req repository.CreateArticleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	article, err := h.uc.Create(req.Title)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp := repository.ArticleResponse(article)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) GetArticle(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if strings.TrimSpace(id) == "" {
		http.Error(w, "article id is required", http.StatusBadRequest)
		return
	}

	article, err := h.uc.GetByID(id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	resp := repository.ArticleResponse(article)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
