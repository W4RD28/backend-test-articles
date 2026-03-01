package repository

import (
	userqueries "backend-test-articles/internal/modules/user/repository/queries/sqlc_gen"
)

type UserRepository struct {
	q *userqueries.Queries
}

func NewUserRepository(q *userqueries.Queries) *UserRepository {
	return &UserRepository{q: q}
}
