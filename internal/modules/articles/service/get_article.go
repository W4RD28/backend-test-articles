package service

import (
	"context"

	"backend-test-articles/internal/modules/articles/domain"
	"backend-test-articles/internal/modules/articles/mapper"
)

func (s *ArticleService) GetArticleByID(ctx context.Context, id int64) (domain.Article, error) {
	data, err := s.repo.GetArticleByID(ctx, id)
	if err != nil {
		return domain.Article{}, err
	}

	return mapper.MapArticle(data), nil
}
