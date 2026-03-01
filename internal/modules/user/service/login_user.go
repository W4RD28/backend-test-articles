package service

import (
	"context"
	"errors"

	"backend-test-articles/internal/modules/user/domain"
	"backend-test-articles/internal/modules/user/mapper"
	"backend-test-articles/pkg/utils"
)

func (s *UserService) LoginUser(ctx context.Context, email, password string) (domain.User, string, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, "", err
	}

	validPassword, err := utils.VerifyPassword(user.Password, password)
	if err != nil {
		return domain.User{}, "", err
	}
	if !validPassword {
		return domain.User{}, "", errors.New("Invalid password")
	}

	token, err := s.jwtManager.EncodeToken(map[string]any{
		"user_id":  user.ID,
		"email":    user.Email,
		"username": user.Username,
	})
	if err != nil {
		return domain.User{}, "", err
	}

	return mapper.MapUser(user), token, nil
}
