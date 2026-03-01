package service

import (
	"backend-test-articles/internal/auth"
	"backend-test-articles/internal/modules/articles/repository"
)

type ArticleService struct {
	repo       *repository.ArticleRepository
	jwtManager *auth.JWTManager
}

func NewArticleService(repo *repository.ArticleRepository, jwtManager *auth.JWTManager) *ArticleService {
	return &ArticleService{repo: repo, jwtManager: jwtManager}
}
