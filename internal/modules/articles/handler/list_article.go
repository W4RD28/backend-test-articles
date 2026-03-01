package handler

import (
	"net/http"
	"strconv"

	"backend-test-articles/pkg/httpx"
	"backend-test-articles/pkg/utils"

	"github.com/go-chi/chi/v5"
)

func (h *ArticleHandler) ListArticles(w http.ResponseWriter, r *http.Request) {
	var params listArticlesParams

	limitStr := chi.URLParam(r, "limit")
	offsetStr := chi.URLParam(r, "offset")

	if limitStr == "" || offsetStr == "" {
		httpx.BadRequest(w, nil, "missing path parameters")
		return
	}

	limit64, err := strconv.ParseInt(limitStr, 10, 32)
	if err != nil {
		httpx.BadRequest(w, err, "invalid limit")
		return
	}
	offset64, err := strconv.ParseInt(offsetStr, 10, 32)
	if err != nil {
		httpx.BadRequest(w, err, "invalid offset")
		return
	}

	params.Limit = int32(limit64)
	params.Offset = int32(offset64)

	if err := utils.ValidateParam(&params); err != nil {
		httpx.BadRequest(w, err, "invalid parameters")
		return
	}

	articles, err := h.svc.ListArticles(r.Context(), params.Limit, params.Offset)
	if err != nil {
		httpx.InternalServer(w, err, "failed to list articles")
		return
	}

	// Return response
	httpx.OK(w, articles)
}

type listArticlesParams struct {
	Limit  int32 `validate:"gt=0"`
	Offset int32 `validate:"gte=0"`
}
