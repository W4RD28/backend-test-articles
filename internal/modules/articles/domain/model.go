package domain

import (
	"time"
)

type ArticleStatus string

const (
	ArticleStatusPublish ArticleStatus = "Publish"
	ArticleStatusDraft   ArticleStatus = "Draft"
	ArticleStatusThrash  ArticleStatus = "Thrash"
)

type Article struct {
	ID        int64         `json:"id"`
	Title     string        `json:"title"`
	Content   string        `json:"content"`
	Category  string        `json:"category"`
	Status    ArticleStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}
