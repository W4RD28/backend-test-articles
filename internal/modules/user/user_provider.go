package user

import (
	"backend-test-articles/internal/auth"
	"backend-test-articles/internal/modules/user/handler"
	"backend-test-articles/internal/modules/user/repository"
	userqueries "backend-test-articles/internal/modules/user/repository/queries/sqlc_gen"
	"backend-test-articles/internal/modules/user/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewProvider(db *pgxpool.Pool, jwtManager *auth.JWTManager) *handler.UserHandler {
	queries := userqueries.New(db)
	repo := repository.NewUserRepository(queries)
	svc := service.NewUserService(repo, jwtManager)
	return handler.NewUserHandler(svc, jwtManager)
}
