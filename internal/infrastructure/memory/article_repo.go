package memory

import (
	"errors"
	"sync"

	"github.com/victoria-2026/article-project/internal/domain"
)

var ErrNotFound = errors.New("article not found")

type ArticleRepository struct {
	mu       sync.RWMutex
	articles map[string]domain.Article
}

func NewArticleRepository() *ArticleRepository {
	return &ArticleRepository{
		articles: make(map[string]domain.Article),
	}
}

func (r *ArticleRepository) Create(article domain.Article) (domain.Article, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.articles[article.ID] = article
	return article, nil
}

func (r *ArticleRepository) GetByID(id string) (domain.Article, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	article, ok := r.articles[id]
	if !ok {
		return domain.Article{}, ErrNotFound
	}

	return article, nil
}
