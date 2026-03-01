package errs

import "errors"

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrNotFound        = errors.New("not found")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrConflict        = errors.New("conflict")
	ErrInternal        = errors.New("internal server error")
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrTimeout         = errors.New("request timeout")
	ErrTooManyRequests = errors.New("too many requests")
	ErrDatabase        = errors.New("database error")
	ErrValidation      = errors.New("validation error")
	ErrParsing         = errors.New("failed to parse request")
	ErrTokenExpired    = errors.New("token expired")
)
