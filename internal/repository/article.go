package repository

import (
	"github.com/victoria-2026/article-project/internal/domain"
)

type ArticleRepository interface {
	Create(article domain.Article) (domain.Article, error)
	GetByID(id string) (domain.Article, error)
}
