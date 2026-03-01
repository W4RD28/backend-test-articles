package service

import (
	"context"
	"errors"

	"backend-test-articles/internal/modules/articles/domain"
	"backend-test-articles/internal/modules/articles/mapper"
	"backend-test-articles/pkg/pagination"

	"github.com/jackc/pgx/v5"
)

func (s *ArticleService) ListArticles(ctx context.Context, limit, offset int32) (pagination.Result[domain.Article], error) {
	count, err := s.repo.CountArticles(ctx)
	if err != nil {
		return pagination.Result[domain.Article]{}, err
	}

	data, err := s.repo.ListArticles(ctx, limit, offset)
	if err != nil {
		return pagination.Result[domain.Article]{}, err
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return pagination.Result[domain.Article]{}, nil
	}
	if err != nil {
		return pagination.Result[domain.Article]{}, err
	}

	paginationMeta := pagination.ResultMetaFromOffset(limit, offset, count)
	if err != nil {
		return pagination.Result[domain.Article]{}, err
	}

	paginated := pagination.Result[domain.Article]{
		Data: mapper.MapArticles(data),
		Meta: paginationMeta,
	}

	return paginated, nil
}
