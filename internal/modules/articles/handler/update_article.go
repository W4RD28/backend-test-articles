package handler

import (
	"net/http"
	"strconv"

	"backend-test-articles/pkg/httpx"
	"backend-test-articles/pkg/utils"

	"github.com/go-chi/chi/v5"
)

type updateArticleRequest struct {
	Title    string `json:"title" validate:"required,min=20"`
	Content  string `json:"content" validate:"required,min=200"`
	Category string `json:"category" validate:"omitempty,min=3"`
	Status   string `json:"status" validate:"required,oneof=Publish Draft Thrash"`
}

type updateArticleResponse struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Category  string `json:"category"`
	Status    string `json:"status"`
	CreatedAt any    `json:"created_at"`
	UpdatedAt any    `json:"updated_at"`
}

func (h *ArticleHandler) UpdateArticle(w http.ResponseWriter, r *http.Request) {
	// Get ID from path
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		httpx.BadRequest(w, nil, "missing article id")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httpx.BadRequest(w, err, "invalid article id")
		return
	}

	var req updateArticleRequest
	if err := utils.BindAndValidate(r, &req); err != nil {
		httpx.BadRequest(w, err, "invalid request body")
		return
	}

	article, err := h.svc.UpdateArticle(
		r.Context(),
		id,
		req.Title,
		req.Content,
		req.Category,
		req.Status,
	)
	if err != nil {
		httpx.InternalServer(w, err, "failed to update article")
		return
	}

	res := updateArticleResponse{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		Category:  article.Category,
		Status:    string(article.Status),
		CreatedAt: article.CreatedAt,
		UpdatedAt: article.UpdatedAt,
	}

	httpx.Updated(w, res)
}
