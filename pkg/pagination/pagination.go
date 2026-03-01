package pagination

import (
	"errors"

	"backend-test-articles/pkg/httpx"
)

type Result[T any] struct {
	Data []T                  `json:"data"`
	Meta httpx.PaginationMeta `json:"meta"`
}

func Meta(page, limit int32, totalItems int64) (httpx.PaginationMeta, error) {
	if page < 1 {
		return httpx.PaginationMeta{}, errors.New("page must be >= 1")
	}
	if limit <= 0 {
		return httpx.PaginationMeta{}, errors.New("limit must be > 0")
	}

	totalPages := (totalItems + int64(limit) - 1) / int64(limit)

	return httpx.PaginationMeta{
		Page:        page,
		Limit:       limit,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		HasNext:     int64(page) < totalPages,
		HasPrevious: page > 1,
	}, nil
}

func ResultMetaFromOffset(limit, offset int32, totalItems int64) httpx.PaginationMeta {
	currentPage := (offset / limit) + 1
	totalPages := (totalItems + int64(limit) - 1) / int64(limit)

	return httpx.PaginationMeta{
		Page:        currentPage,
		Limit:       limit,
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		HasNext:     int64(offset+limit) < totalItems,
		HasPrevious: offset > 0,
	}
}
