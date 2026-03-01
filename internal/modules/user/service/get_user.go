package service

import (
	"context"
	"errors"

	"backend-test-articles/internal/modules/user/domain"
	"backend-test-articles/internal/modules/user/mapper"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	data, err := s.repo.GetUserByID(ctx, id)
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, err
	}

	return mapper.MapUser(data), nil
}

func (s *UserService) GetUserByUsername(ctx context.Context, username string) (domain.User, error) {
	data, err := s.repo.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, nil
	}
	if err != nil {
		return domain.User{}, err
	}

	return mapper.MapUser(data), nil
}
