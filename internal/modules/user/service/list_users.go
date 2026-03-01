package service

import (
	"context"
	"errors"

	"backend-test-articles/internal/modules/user/domain"
	"backend-test-articles/internal/modules/user/mapper"
	"backend-test-articles/pkg/pagination"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *UserService) ListUsers(ctx context.Context, search string, page, limit int32) (pagination.Result[domain.User], error) {
	count, err := s.repo.CountUsers(
		ctx,
		pgtype.Text{
			String: search,
			Valid:  true,
		},
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return pagination.Result[domain.User]{}, nil
	}
	if err != nil {
		return pagination.Result[domain.User]{}, err
	}

	data, err := s.repo.ListUsers(
		ctx,
		pgtype.Text{
			String: search,
			Valid:  true,
		},
		page,
		limit,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return pagination.Result[domain.User]{}, nil
	}
	if err != nil {
		return pagination.Result[domain.User]{}, err
	}

	paginationMeta, err := pagination.Meta(page, limit, count)
	if err != nil {
		return pagination.Result[domain.User]{}, err
	}

	paginated := pagination.Result[domain.User]{
		Data: mapper.MapUsers(data),
		Meta: paginationMeta,
	}

	return paginated, nil
}
