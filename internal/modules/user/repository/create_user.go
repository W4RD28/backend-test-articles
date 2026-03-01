package repository

import (
	"context"

	userqueries "backend-test-articles/internal/modules/user/repository/queries/sqlc_gen"
)

func (r *UserRepository) CreateUser(ctx context.Context, user userqueries.CreateUserParams) (userqueries.User, error) {
	data, err := r.q.CreateUser(ctx, user)
	if err != nil {
		return userqueries.User{}, err
	}

	return data, nil
}
