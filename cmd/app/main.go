package app

import (
	"log"
	"net/http"
	"os"

	"github.com/victoria-2026/article-project/internal/infrastructure/memory"
	httpTransport "github.com/victoria-2026/article-project/internal/transport/http"
	"github.com/victoria-2026/article-project/internal/usecase"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	repo := memory.NewArticleRepository()
	uc := usecase.NewArticleUseCase(repo)
	handler := httpTransport.NewHandler(uc)
	router := httpTransport.NewRouter(handler)

	log.Printf("starting server on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
