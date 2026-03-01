package repository

import (
	"context"

	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"
)

func (r *ArticleRepository) CreateArticle(ctx context.Context, article articlesqueries.CreateArticleParams) (articlesqueries.Article, error) {
	data, err := r.q.CreateArticle(ctx, article)
	if err != nil {
		return articlesqueries.Article{}, err
	}

	return data, nil
}
