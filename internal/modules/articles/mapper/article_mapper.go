package mapper

import (
	"time"

	"backend-test-articles/internal/modules/articles/domain"
	articlesqueries "backend-test-articles/internal/modules/articles/repository/queries/sqlc_gen"
)

func MapArticle(article articlesqueries.Article) domain.Article {
	var category string
	if article.Category.Valid {
		category = article.Category.String
	}

	var createdAt time.Time
	if article.CreatedDate.Valid {
		createdAt = article.CreatedDate.Time
	}

	var updatedAt time.Time
	if article.UpdatedDate.Valid {
		updatedAt = article.UpdatedDate.Time
	}

	return domain.Article{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		Category:  category,
		Status:    domain.ArticleStatus(article.Status),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

func MapArticles(articles []articlesqueries.Article) []domain.Article {
	mapped := make([]domain.Article, 0, len(articles))
	for _, a := range articles {
		mapped = append(mapped, MapArticle(a))
	}
	return mapped
}
