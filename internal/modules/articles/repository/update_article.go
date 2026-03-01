package repository

import (
	"context"

	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"
)

func (r *ArticleRepository) UpdateArticle(ctx context.Context, article articlesqueries.UpdateArticleParams) (articlesqueries.Article, error) {
	data, err := r.q.UpdateArticle(ctx, article)
	if err != nil {
		return articlesqueries.Article{}, err
	}

	return data, nil
}
