package usecase

import (
	"time"

	"github.com/google/uuid"

	"github.com/victoria-2026/article-project/internal/domain"
	"github.com/victoria-2026/article-project/internal/repository"
)

type ArticleUseCase struct {
	repo repository.ArticleRepository
}

func NewArticleUseCase(repo repository.ArticleRepository) *ArticleUseCase {
	return &ArticleUseCase{repo: repo}
}

func (uc *ArticleUseCase) Create(title string) (domain.Article, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return domain.Article{}, err
	}
	article := domain.Article{
		ID:        id.String(),
		Title:     title,
		CreatedAt: time.Now().UTC(),
	}

	return uc.repo.Create(article)
}

func (uc *ArticleUseCase) GetByID(id string) (domain.Article, error) {
	return uc.repo.GetByID(id)
}
