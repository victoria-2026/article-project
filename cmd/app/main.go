package main

import (
	"log"
	"net/http"

	"github.com/victoria-2026/article-project/internal/infrastructure/memory"
	httpTransport "github.com/victoria-2026/article-project/internal/transport/http"
	"github.com/victoria-2026/article-project/internal/usecase"
	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Sync()

	repo := memory.NewArticleRepository()
	uc := usecase.NewArticleUseCase(repo)
	handler := httpTransport.NewHandler(uc)
	router := httpTransport.NewRouter(handler, logger)

	logger.Info("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
