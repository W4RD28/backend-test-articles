package utils

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/form/v4"
	"github.com/go-playground/validator/v10"
)

var (
	validate = validator.New()
	decoder  = form.NewDecoder()
)

func BindAndValidate(r *http.Request, dst any) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return err
	}
	return validate.Struct(dst)
}

func ValidateParam(dst any) error {
	return validate.Struct(dst)
}

func BindQuery[T any](r *http.Request) (T, error) {
	var dst T
	err := decoder.Decode(&dst, r.URL.Query())
	return dst, err
}

func BindQueryAndValidate[T any](r *http.Request) (T, error) {
	var dst T
	if err := decoder.Decode(&dst, r.URL.Query()); err != nil {
		return dst, err
	}
	if err := validate.Struct(dst); err != nil {
		return dst, err
	}
	return dst, nil
}
