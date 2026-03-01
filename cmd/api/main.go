package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend-test-articles/internal/auth"
	"backend-test-articles/internal/config"
	server "backend-test-articles/internal/http"
	"backend-test-articles/internal/infra/db"
	"backend-test-articles/pkg/logger"
)

func main() {
	cfg := config.LoadConfig()

	// Init logger
	logger.Init(cfg.Logger)
	log := logger.Logger
	log.Info().Str("env", cfg.App.Env).Msg("Starting application")

	// Connect to database
	dbpool := db.Connect(cfg.DB.URL)
	defer dbpool.Close()

	jwtManager := auth.NewJWTManager(cfg.JWT)

	// Initiate routes
	router := server.NewRouter(log, dbpool, jwtManager)

	// Setup server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.App.Port),
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		log.Info().Str("port", cfg.App.Port).Msg("Server running")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server error")
		}
	}()

	// Listen for SIGINT/SIGTERM
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Info().Msg("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Graceful shutdown failed")
	} else {
		log.Info().Msg("Server stopped")
	}
}
