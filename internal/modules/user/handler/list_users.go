package handler

import (
	"net/http"

	"backend-test-articles/pkg/httpx"
	"backend-test-articles/pkg/utils"
)

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	query, err := utils.BindQueryAndValidate[ListUsersQuery](r)
	if err != nil {
		httpx.BadRequest(w, err, "Invalid request")
		return
	}

	data, err := h.svc.ListUsers(
		r.Context(),
		query.Search,
		query.Page,
		query.Limit,
	)
	if err != nil {
		httpx.InternalServer(w, err, "Failed to list users")
		return
	}

	httpx.OKPaginated(w, data.Data, data.Meta)
}

type ListUsersQuery struct {
	httpx.PaginationRequest
	Search string `form:"search"`
}
