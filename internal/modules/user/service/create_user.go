package service

import (
	"context"
	"errors"

	"backend-test-articles/internal/modules/user/domain"
	"backend-test-articles/internal/modules/user/mapper"
	userqueries "backend-test-articles/internal/modules/user/repository/queries/sqlc_gen"
	"backend-test-articles/pkg/utils"

	"github.com/jackc/pgx/v5"
)

func (s *UserService) CreateUser(ctx context.Context, username, email, password string) (domain.User, error) {
	// check if there's already email and username each in that order
	_, err := s.repo.GetUserByEmail(ctx, email)
	if err == nil {
		return domain.User{}, errors.New("user with email already exists")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, err
	}

	_, err = s.repo.GetUserByUsername(ctx, username)
	if err == nil {
		return domain.User{}, errors.New("user with username already exists")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, err
	}

	hashed, err := utils.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}

	data, err := s.repo.CreateUser(ctx, userqueries.CreateUserParams{
		Email:    email,
		Username: username,
		Password: hashed,
	})
	if err != nil {
		return domain.User{}, err
	}

	return mapper.MapUser(data), nil
}
