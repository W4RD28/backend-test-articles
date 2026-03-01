package repository

import (
	"context"

	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"
)

func (r *ArticleRepository) GetArticleByID(ctx context.Context, id int64) (articlesqueries.Article, error) {
	data, err := r.q.GetArticleByID(ctx, id)
	if err != nil {
		return articlesqueries.Article{}, err
	}

	return data, nil
}
