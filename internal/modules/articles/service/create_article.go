package service

import (
	"context"

	"backend-test-articles/internal/modules/articles/domain"
	"backend-test-articles/internal/modules/articles/mapper"
	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"

	"github.com/jackc/pgx/v5/pgtype"
)

func (r *ArticleService) CreateArticle(ctx context.Context, title, content, category, status string) (domain.Article, error) {
	data, err := r.repo.CreateArticle(ctx, articlesqueries.CreateArticleParams{
		Title:   title,
		Content: content,
		Category: pgtype.Text{
			String: category,
			Valid:  category != "",
		},
		Status: status,
	})
	if err != nil {
		return domain.Article{}, err
	}

	return mapper.MapArticle(data), nil
}
