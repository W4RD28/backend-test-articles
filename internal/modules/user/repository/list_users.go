package repository

import (
	"context"

	userqueries "backend-test-articles/internal/modules/user/repository/queries/sqlc_gen"

	"github.com/jackc/pgx/v5/pgtype"
)

func (r *UserRepository) ListUsers(ctx context.Context, search pgtype.Text, page, limit int32) ([]userqueries.User, error) {
	offset := (page - 1) * limit

	data, err := r.q.ListUsers(ctx, userqueries.ListUsersParams{
		Column1: search,
		Limit:   limit,
		Offset:  offset,
	})
	if err != nil {
		return []userqueries.User{}, err
	}

	return data, nil
}

func (r *UserRepository) CountUsers(ctx context.Context, search pgtype.Text) (int64, error) {
	data, err := r.q.CountUsers(ctx, search)
	if err != nil {
		return 0, err
	}

	return data, nil
}
