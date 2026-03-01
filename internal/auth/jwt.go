package auth

import (
	"net/http"
	"time"

	"backend-test-articles/internal/config"

	"github.com/go-chi/jwtauth/v5"
)

type JWTManager struct {
	TokenAuth     *jwtauth.JWTAuth
	Secret        string
	Issuer        string
	ExpireMinutes int
}

func NewJWTManager(cfg config.JWTConfig) *JWTManager {
	return &JWTManager{
		TokenAuth:     jwtauth.New("HS256", []byte(cfg.Secret), nil),
		Secret:        cfg.Secret,
		Issuer:        cfg.Issuer,
		ExpireMinutes: cfg.ExpireMinutes,
	}
}

func (j *JWTManager) EncodeToken(claims map[string]any) (string, error) {
	claims["iss"] = j.Issuer
	claims["exp"] = time.Now().Add(time.Minute * time.Duration(j.ExpireMinutes)).Unix()

	_, tokenString, err := j.TokenAuth.Encode(claims)
	return tokenString, err
}

func (j *JWTManager) Verifier() func(http.Handler) http.Handler {
	return jwtauth.Verifier(j.TokenAuth)
}

func (j *JWTManager) Authenticator() func(http.Handler) http.Handler {
	return jwtauth.Authenticator(j.TokenAuth)
}
