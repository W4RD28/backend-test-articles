package repository

import (
	"context"

	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"
)

func (r *ArticleRepository) ListArticles(ctx context.Context, limit, offset int32) ([]articlesqueries.Article, error) {
	data, err := r.q.ListArticles(ctx, articlesqueries.ListArticlesParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return []articlesqueries.Article{}, err
	}

	return data, nil
}

func (r *ArticleRepository) CountArticles(ctx context.Context) (int64, error) {
	data, err := r.q.CountArticles(ctx)
	if err != nil {
		return 0, err
	}

	return data, nil
}
