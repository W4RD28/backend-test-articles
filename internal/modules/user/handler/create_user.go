package handler

import (
	"net/http"

	"backend-test-articles/pkg/httpx"
	"backend-test-articles/pkg/utils"
)

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest

	if err := utils.BindAndValidate(r, &req); err != nil {
		httpx.BadRequest(w, err, "Invalid request")
		return
	}

	user, err := h.svc.CreateUser(r.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		httpx.InternalServer(w, err, "Failed to create user")
		return
	}

	res := createUserResponse{
		ID:       user.ID.String(),
		Username: user.Username,
		Email:    user.Email,
	}

	httpx.Created(w, res)
}

type createUserRequest struct {
	Username string `json:"username" validate:"required,min=3,max=32"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type createUserResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}
