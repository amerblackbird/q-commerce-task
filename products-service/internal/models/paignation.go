package models

// SortBy represents a sorting option with field and direction
type SortBy struct {
	Field     string // name of the field to sort by
	Direction string // "asc" or "desc"
}

// Helper function to create a SortBy instance
type PaginationOption[T any] struct {
	Limit  int       `json:"limit" validate:"min=1,max=100"`
	Offset int       `json:"offset" validate:"min=0"`
	Filter *T        `json:"filter,omitempty"`
	SortBy *[]SortBy `json:"sort_by,omitempty"` // is query name+as,price+desc
}

// Domain model for paginated response
type Pagination[T any] struct {
	Data       []*T `json:"data"`
	Total      int  `json:"total"`
	Page       int  `json:"page"`
	PageSize   int  `json:"page_size"`
	TotalPages int  `json:"total_pages"`
}

// Helper function to create pagination options
func NewPaginationOption[T any](limit, offset int, sortBy *[]SortBy, filter *T) *PaginationOption[T] {
	return &PaginationOption[T]{
		Limit:  limit,
		Offset: offset,
		SortBy: sortBy,
		Filter: filter,
	}
}

type FindOneOption[T any] struct {
	Filter *T `json:"filter,omitempty"`
}

// Helper function to create find one options
func NewFindOneOption[T any](filter *T) *FindOneOption[T] {
	return &FindOneOption[T]{
		Filter: filter,
	}
}
