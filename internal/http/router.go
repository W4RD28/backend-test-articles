package server

import (
	"net/http"
	"time"

	"backend-test-articles/internal/auth"
	"backend-test-articles/internal/modules/articles"
	"backend-test-articles/internal/modules/user"
	"backend-test-articles/pkg/logger"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

func NewRouter(log zerolog.Logger, db *pgxpool.Pool, jwtManager *auth.JWTManager) http.Handler {
	// Create HTTP router
	router := chi.NewRouter()

	// Use chi built-in middlewares (except logger)
	router.Use(
		middleware.RequestID,                            // Injects a request ID into the context
		middleware.RealIP,                               // Gets the real IP from X-Forwarded-For or X-Real-IP
		middleware.Recoverer,                            // Recovers from panics and returns 500
		middleware.Heartbeat("/healthz"),                // Health check endpoint
		middleware.Timeout(60*time.Second),              // Cancels context after 60s
		middleware.Compress(5),                          // Enables gzip compression (level 5)
		middleware.AllowContentType("application/json"), // Only allow JSON requests
	)

	// Custom logging middleware using zerolog
	router.Use(logger.Middleware(log))
	router.Use(logger.Recoverer(log))

	// CORS config — customize as needed
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // or restrict to your frontend
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300, // 5 minutes
	}))

	// TODO: Initiate modules here
	userProvider := user.NewProvider(db, jwtManager)
	articleProvider := articles.NewProvider(db, jwtManager)

	// TODO: Mount routes from modules here
	router.Route("/api", func(api chi.Router) {
		// Placeholder route
		api.Get("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("API Root"))
		})

		api.Mount("/users", userProvider.Router())
		api.Mount("/article", articleProvider.Router())
	})

	return router
}
