package httpx

import (
	"net/http"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"message,omitempty"`
}

func Error(w http.ResponseWriter, status int, err error, message string) {
	JSON(w, status, ErrorResponse{
		Error:   message,
		Details: err.Error(),
	})
}

func BadRequest(w http.ResponseWriter, err error, message string) {
	Error(w, http.StatusBadRequest, err, message)
}

func Unauthorized(w http.ResponseWriter, err error, message string) {
	Error(w, http.StatusUnauthorized, err, message)
}

func Forbidden(w http.ResponseWriter, err error, message string) {
	Error(w, http.StatusForbidden, err, message)
}

func NotFound(w http.ResponseWriter, err error, message string) {
	Error(w, http.StatusNotFound, err, message)
}

func Conflict(w http.ResponseWriter, err error, message string) {
	Error(w, http.StatusConflict, err, message)
}

func InternalServer(w http.ResponseWriter, err error, message string) {
	Error(w, http.StatusInternalServerError, err, message)
}
