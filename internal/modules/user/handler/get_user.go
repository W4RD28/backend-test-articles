package handler

import (
	"net/http"

	"backend-test-articles/pkg/httpx"
	"backend-test-articles/pkg/utils"

	"github.com/go-chi/chi/v5"
)

func (h *UserHandler) GetUserByUsername(w http.ResponseWriter, r *http.Request) {
	username := usernameParam{
		Username: chi.URLParam(r, "username"),
	}

	if err := utils.ValidateParam(&username); err != nil {
		httpx.BadRequest(w, err, "Invalid request")
		return
	}

	user, err := h.svc.GetUserByUsername(r.Context(), username.Username)
	if err != nil {
		httpx.InternalServer(w, err, "Failed to get user")
		return
	}

	httpx.OK(w, user)
}

type usernameParam struct {
	Username string `validate:"required,min=3,max=32"`
}
