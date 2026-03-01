package httpx

import (
	"encoding/json"
	"net/http"
)

type SuccessResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type PaginatedResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data"`
	Meta    any    `json:"meta"`
}

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, SuccessResponse{
		Message: "success",
		Data:    data,
	})
}

func OKPaginated(w http.ResponseWriter, data any, meta any) {
	JSON(w, http.StatusOK, PaginatedResponse{
		Message: "success",
		Data:    data,
		Meta:    meta,
	})
}

func Created(w http.ResponseWriter, data any) {
	JSON(w, http.StatusCreated, SuccessResponse{
		Message: "created",
		Data:    data,
	})
}

func Updated(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, SuccessResponse{
		Message: "updated",
		Data:    data,
	})
}

func Deleted(w http.ResponseWriter) {
	JSON(w, http.StatusOK, SuccessResponse{
		Message: "deleted",
	})
}
