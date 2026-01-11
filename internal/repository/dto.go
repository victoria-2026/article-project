package repository

import "time"

type CreateArticleRequest struct {
	Title string `json:"title"`
}

type ArticleResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}
