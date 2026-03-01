package handler

import (
	"net/http"

	"backend-test-articles/pkg/httpx"
	"backend-test-articles/pkg/utils"
)

func (h *UserHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var req loginUserRequest

	if err := utils.BindAndValidate(r, &req); err != nil {
		httpx.BadRequest(w, err, "Invalid request")
		return
	}

	user, token, err := h.svc.LoginUser(r.Context(), req.Email, req.Password)
	if err != nil {
		httpx.InternalServer(w, err, "Failed to login")
		return
	}

	userResponse := userResponse{
		ID:       user.ID.String(),
		Username: user.Username,
		Email:    user.Email,
	}

	res := loginUserResponse{
		Token: token,
		User:  userResponse,
	}

	httpx.OK(w, res)
}

type loginUserRequest struct {
	// Username string `json:"username" validate:"required,min=3,max=32"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type userResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type loginUserResponse struct {
	User  userResponse `json:"user"`
	Token string       `json:"token"`
}
