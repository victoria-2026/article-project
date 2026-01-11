package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"github.com/victoria-2026/article-project/internal/config"
	"github.com/victoria-2026/article-project/internal/infrastructure/logger"
	"github.com/victoria-2026/article-project/internal/infrastructure/memory"
	httpTransport "github.com/victoria-2026/article-project/internal/transport/http"
	"github.com/victoria-2026/article-project/internal/usecase"
)

func main() {
	cfg := config.Load()
	appLogger, err := logger.New(cfg.App.LogLevel)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer appLogger.Sync()

	appLogger.Info("Configuration loaded",
		zap.String("port", cfg.Server.Port),
		zap.String("env", cfg.App.Environment),
		zap.String("log_level", cfg.App.LogLevel),
	)

	repo := memory.NewArticleRepository()
	uc := usecase.NewArticleUseCase(repo)
	handler := httpTransport.NewHandler(uc)
	router := httpTransport.NewRouter(handler, appLogger)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}
	go func() {
		appLogger.Info("Starting server", zap.String("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			appLogger.Fatal("Server failed to start", zap.Error(err))
		}
	}()
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	sig := <-c
	appLogger.Info("Received shutdown signal", zap.String("signal", sig.String()))

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	appLogger.Info("Shutting down server...")
	if err = srv.Shutdown(ctx); err != nil {
		appLogger.Error("Server forced to shutdown", zap.Error(err))
	}

	appLogger.Info("Server stopped gracefully")
}
