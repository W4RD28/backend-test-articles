package service

import (
	"context"

	"backend-test-articles/internal/modules/articles/domain"
	"backend-test-articles/internal/modules/articles/mapper"
	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"

	"github.com/jackc/pgx/v5/pgtype"
)

func (s *ArticleService) UpdateArticle(ctx context.Context, id int64, title, content, category, status string) (domain.Article, error) {
	data, err := s.repo.UpdateArticle(ctx, articlesqueries.UpdateArticleParams{
		ID:      id,
		Title:   title,
		Content: content,
		Category: pgtype.Text{
			String: category,
			Valid:  category != "",
		},
		Status: status,
	},
	)
	if err != nil {
		return domain.Article{}, err
	}

	return mapper.MapArticle(data), nil
}
