package repository

import (
	"context"

	userqueries "backend-test-articles/internal/modules/user/repository/queries/sqlc_gen"

	"github.com/google/uuid"
)

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (userqueries.User, error) {
	data, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return userqueries.User{}, err
	}

	return data, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (userqueries.User, error) {
	data, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return userqueries.User{}, err
	}

	return data, nil
}

func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (userqueries.User, error) {
	data, err := r.q.GetUserByUsername(ctx, username)
	if err != nil {
		return userqueries.User{}, err
	}

	return data, nil
}
