package handler

import (
	"net/http"

	"backend-test-articles/internal/auth"
	"backend-test-articles/internal/modules/articles/service"

	"github.com/go-chi/chi/v5"
)

type ArticleHandler struct {
	svc *service.ArticleService
	jwt *auth.JWTManager
}

func NewArticleHandler(svc *service.ArticleService, jwt *auth.JWTManager) *ArticleHandler {
	return &ArticleHandler{svc: svc, jwt: jwt}
}

func (h *ArticleHandler) Router() http.Handler {
	r := chi.NewRouter()

	r.Post("/", h.CreateArticle)
	r.Get("/{limit}/{offset}", h.ListArticles)
	r.Get("/{id}", h.GetArticleByID)
	r.Put("/{id}", h.UpdateArticle)
	r.Delete("/{id}", h.DeleteArticle)
	// r.Group(func(protected chi.Router) {
	// 	protected.Use(h.jwt.Verifier())
	// 	protected.Use(h.jwt.Authenticator())
	// 	protected.Get("/{articlename}", h.GetArticleByArticlename)
	// 	protected.Get("/list", h.ListArticles)
	// 	// Add more protected endpoints here
	// })

	return r
}
