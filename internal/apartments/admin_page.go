package apartments

// Pagination is the paging block of an admin list response.
type Pagination struct {
	Page       int64 `json:"page"`
	Limit      int64 `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"totalPages"`
}

// PageDto is one page of the admin apartment list.
type PageDto struct {
	Apartments []SummaryDto  `json:"apartments"`
	Hoa        *HoaNoticeDto `json:"hoa"`
	Pagination Pagination    `json:"pagination"`
}

// UnassignedPageDto is one page of HOAs with unassigned apartments. Pages are
// made of whole HOAs, so groups never split across pages.
type UnassignedPageDto struct {
	Hoas       []UnassignedHoaDto `json:"hoas"`
	Pagination Pagination         `json:"pagination"`
}

// SetActiveDto is the answer of an apartment status change.
type SetActiveDto struct {
	ID       string `json:"id"`
	IsActive bool   `json:"isActive"`
}
