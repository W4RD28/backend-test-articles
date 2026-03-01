package repository

import (
	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"
)

type ArticleRepository struct {
	q *articlesqueries.Queries
}

func NewArticleRepository(q *articlesqueries.Queries) *ArticleRepository {
	return &ArticleRepository{q: q}
}
