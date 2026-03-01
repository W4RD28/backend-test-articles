package handler

import (
	"net/http"

	"backend-test-articles/internal/auth"
	"backend-test-articles/internal/modules/user/service"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	svc *service.UserService
	jwt *auth.JWTManager
}

func NewUserHandler(svc *service.UserService, jwt *auth.JWTManager) *UserHandler {
	return &UserHandler{svc: svc, jwt: jwt}
}

func (h *UserHandler) Router() http.Handler {
	r := chi.NewRouter()

	r.Post("/register", h.CreateUser)
	r.Post("/login", h.LoginUser)

	r.Group(func(protected chi.Router) {
		protected.Use(h.jwt.Verifier())
		protected.Use(h.jwt.Authenticator())
		protected.Get("/{username}", h.GetUserByUsername)
		protected.Get("/list", h.ListUsers)
		// Add more protected endpoints here
	})

	return r
}
