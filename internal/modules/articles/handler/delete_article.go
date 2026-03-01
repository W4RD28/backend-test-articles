package handler

import (
	"net/http"
	"strconv"

	"backend-test-articles/pkg/httpx"
	"backend-test-articles/pkg/utils"

	"github.com/go-chi/chi/v5"
)

func (h *ArticleHandler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
	var params deleteArticleByIDParams

	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		httpx.BadRequest(w, nil, "missing path parameters")
		return
	}

	id64, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		httpx.BadRequest(w, err, "invalid id")
		return
	}

	if err := utils.ValidateParam(&params); err != nil {
		httpx.BadRequest(w, err, "invalid parameters")
		return
	}

	error := h.svc.DeleteArticle(r.Context(), id64)
	if error != nil {
		httpx.InternalServer(w, err, "Failed to delete article")
		return
	}

	httpx.Deleted(w)
}

type deleteArticleByIDParams struct {
	ID int64 `json:"id"`
}
