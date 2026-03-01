package mapper

import (
	"backend-test-articles/internal/modules/user/domain"
	userqueries "backend-test-articles/internal/modules/user/repository/queries/sqlc_gen"
)

func MapUser(user userqueries.User) domain.User {
	return domain.User{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Password:  user.Password,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func MapUsers(users []userqueries.User) []domain.User {
	mapped := make([]domain.User, 0, len(users))
	for _, u := range users {
		mapped = append(mapped, MapUser(u))
	}
	return mapped
}
