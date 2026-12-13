package apartments

// Pagination is the paging block of an admin list response.
type Pagination struct {
	_          struct{} `description:"Pagination fields of a list answer: current page (from 1), page size and total row count."`
	Page       int64    `json:"page" example:"1" required:"true" description:"The current page, starting at 1."`
	Limit      int64    `json:"limit" example:"20" required:"true" description:"How many rows one page holds."`
	Total      int64    `json:"total" example:"42" required:"true" description:"How many rows match in total."`
	TotalPages int64    `json:"totalPages" description:"Total number of pages at the current page size; a count, never negative." example:"42" required:"true"`
}

// PageDto is one page of the admin apartment list.
type PageDto struct {
	_          struct{}      `description:"One page of apartments for administration, with pagination fields."`
	Apartments []SummaryDto  `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
	Hoa        *HoaNoticeDto `json:"hoa" description:"The homeowners' association this entry belongs to; see HoaNameOnly." required:"true"`
	Pagination Pagination    `json:"pagination" description:"Pagination fields of the page (page, limit, total, totalPages); see Pagination." required:"true"`
}

// UnassignedPageDto is one page of HOAs with unassigned apartments. Pages are
// made of whole HOAs, so groups never split across pages.
type UnassignedPageDto struct {
	_          struct{}           `description:"One page of apartments that have no assigned account yet, with pagination fields."`
	Hoas       []UnassignedHoaDto `json:"hoas" description:"Homeowners' associations on this page, ordered by name; empty when none match." required:"true"`
	Pagination Pagination         `json:"pagination" description:"Pagination fields of the page (page, limit, total, totalPages); see Pagination." required:"true"`
}

// SetActiveDto is the answer of an apartment status change.
type SetActiveDto struct {
	_        struct{} `description:"Result of activating or deactivating an apartment: its id and new active flag."`
	ID       string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	IsActive bool     `json:"isActive" description:"True when the apartment is active and visible to its tenant; inactive apartments are hidden from tenants." example:"true" required:"true"`
}
