// Package admin holds the pure rules and DTOs of the admin area: statistics rows, their
// formatting and the paging of the admin lists.
package admin

// Pagination is the paging block of an admin list response.
type Pagination struct {
	Page       int64 `json:"page" example:"1" required:"true" description:"The current page, starting at 1."`
	Limit      int64 `json:"limit" example:"20" required:"true" description:"How many rows one page holds."`
	Total      int64 `json:"total" example:"42" required:"true" description:"How many rows match in total."`
	TotalPages int64 `json:"totalPages" description:"Total number of pages at the current page size; a count, never negative." example:"42" required:"true"`
}

// ToPagination fills the paging block: totalPages is Math.ceil(total / limit).
func ToPagination(page, limit, total int64) Pagination {
	return Pagination{Page: page, Limit: limit, Total: total, TotalPages: (total + limit - 1) / limit}
}

// Skip is the number of rows before the page.
func Skip(page, limit int64) int64 { return (page - 1) * limit }
