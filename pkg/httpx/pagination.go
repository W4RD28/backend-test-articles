package httpx

type PaginationMeta struct {
	Page        int32 `json:"page"`
	Limit       int32 `json:"limit"`
	TotalItems  int64 `json:"total_items"`
	TotalPages  int64 `json:"total_pages"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`
}

type PaginationRequest struct {
	Page  int32 `json:"page" form:"page"`
	Limit int32 `json:"limit" form:"limit"`
}
