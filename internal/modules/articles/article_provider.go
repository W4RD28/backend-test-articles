package articles

import (
	"backend-test-articles/internal/auth"
	"backend-test-articles/internal/modules/articles/handler"
	"backend-test-articles/internal/modules/articles/repository"
	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"
	"backend-test-articles/internal/modules/articles/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewProvider(db *pgxpool.Pool, jwtManager *auth.JWTManager) *handler.ArticleHandler {
	queries := articlesqueries.New(db)
	repo := repository.NewArticleRepository(queries)
	svc := service.NewArticleService(repo, jwtManager)
	return handler.NewArticleHandler(svc, jwtManager)
}
