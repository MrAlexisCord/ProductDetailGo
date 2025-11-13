package paging

// PagedRequest represents a request with paging parameters
type PagedRequest struct {
	// Page number (1-based)
	Page int `form:"page" json:"page" binding:"omitempty,min=1" default:"1"`
	// Page size (max 100)
	PageSize int `form:"page_size" json:"page_size" binding:"omitempty,min=1,max=100" default:"10"`
}

// GetOffset calculates the offset for database queries
func (p PagedRequest) GetOffset() int {
	if p.Page <= 1 {
		return 0
	}
	return (p.Page - 1) * p.GetPageSize()
}

// GetPageSize returns the page size, defaulting to 10 if not set
func (p PagedRequest) GetPageSize() int {
	if p.PageSize <= 0 {
		return 10
	}
	if p.PageSize > 100 {
		return 100
	}
	return p.PageSize
}

// PaginationInfo represents pagination metadata
type PaginationInfo struct {
	// Current page (1-based)
	Page int `json:"page"`
	// Page size
	PageSize int `json:"page_size"`
	// Total number of items
	Total int64 `json:"total"`
	// Total number of pages
	TotalPages int `json:"total_pages"`
	// Has next page
	HasNext bool `json:"has_next"`
	// Has previous page
	HasPrevious bool `json:"has_previous"`
}

// PagedResponse represents a paged response
type PagedResponse[T any] struct {
	// Current page (1-based)
	Page int `json:"page"`
	// Page size
	PageSize int `json:"page_size"`
	// Total number of items
	Total int64 `json:"total"`
	// Total number of pages
	TotalPages int `json:"total_pages"`
	// Items for current page
	Items []T `json:"items"`
	// Has next page
	HasNext bool `json:"has_next"`
	// Has previous page
	HasPrevious bool `json:"has_previous"`
}

// NewPagedResponse creates a new paged response
func NewPagedResponse[T any](items []T, total int64, page, pageSize int) PagedResponse[T] {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if totalPages <= 0 {
		totalPages = 1
	}

	return PagedResponse[T]{
		Page:        page,
		PageSize:    pageSize,
		Total:       total,
		TotalPages:  totalPages,
		Items:       items,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
}