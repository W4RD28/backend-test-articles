package handler

import (
	"net/http"

	"backend-test-articles/pkg/httpx"
	"backend-test-articles/pkg/utils"
)

func (h *ArticleHandler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	var req createArticleRequest

	if err := utils.BindAndValidate(r, &req); err != nil {
		httpx.BadRequest(w, err, "Invalid request")
		return
	}

	article, err := h.svc.CreateArticle(
		r.Context(),
		req.Title,
		req.Content,
		req.Category,
		req.Status,
	)
	if err != nil {
		httpx.InternalServer(w, err, "Failed to create article")
		return
	}

	res := createArticleResponse{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		Category:  article.Category,
		Status:    string(article.Status),
		CreatedAt: article.CreatedAt,
		UpdatedAt: article.UpdatedAt,
	}

	httpx.Created(w, res)
}

type createArticleRequest struct {
	Title    string `json:"title" validate:"required,min=20"`
	Content  string `json:"content" validate:"required,min=200"`
	Category string `json:"category" validate:"omitempty,min=3"`
	Status   string `json:"status" validate:"required,oneof=Publish Draft Thrash"`
}

type createArticleResponse struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Category  string `json:"category"`
	Status    string `json:"status"`
	CreatedAt any    `json:"created_at"`
	UpdatedAt any    `json:"updated_at"`
}
