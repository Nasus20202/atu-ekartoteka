package dataimport

// YearStatus marks a year of the balance overview.
type YearStatus string

// The year statuses.
const (
	YearOK      YearStatus = "ok"
	YearWarning YearStatus = "warning"
	YearError   YearStatus = "error"
)

// RecordStatus compares an apartment record with the next stored year.
type RecordStatus string

// The record statuses.
const (
	RecordMatch    RecordStatus = "match"
	RecordMismatch RecordStatus = "mismatch"
	RecordEnded    RecordStatus = "ended"
	RecordLast     RecordStatus = "last"
)

// YearRecord is one apartment record of a year.
type YearRecord struct {
	_              struct{}     `description:"One imported year row of an apartment: labels, balances in PLN and new-record flags."`
	ApartmentLabel string       `json:"apartmentLabel" description:"Human-readable label of the apartment (its address), as printed or exported; never empty." example:"Lipowa 5/1" required:"true"`
	OwnerID        string       `json:"ownerId" description:"External identifier of the owner in the legacy export; empty when unknown." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Opening        string       `json:"opening" description:"Opening balance of the year in PLN as a decimal string; positive means the tenant owed that amount at the start of the year." example:"45.20" required:"true"`
	Closing        string       `json:"closing" description:"Closing balance of the year in PLN as a decimal string; positive means the tenant still owes that amount, negative means an overpayment in the tenant's favour." example:"120.60" required:"true"`
	NextOpening    *string      `json:"nextOpening" description:"Opening balance carried from the previous year, in PLN as a decimal string; positive means owed by the tenant." example:"45.20" required:"true"`
	Difference     *string      `json:"difference" description:"Difference between two compared amounts in PLN as a decimal string; positive means the first amount is larger." example:"12.30" required:"true"`
	Status         RecordStatus `json:"status" enum:"match,mismatch,ended,last" required:"true" description:"How the year's record compares with the stored data: match, mismatch, ended or last." example:"match"`
	IsNew          bool         `json:"isNew" example:"true" required:"true" description:"Whether the year is new in the import, with no earlier record for it."`
}

// YearBalanceSummary is a year of one HOA before its status is known.
type YearBalanceSummary struct {
	Year              int          `json:"year"`
	OpeningBalance    string       `json:"openingBalance"`
	CalculatedClosing string       `json:"calculatedClosing"`
	ClosingMismatch   bool         `json:"closingMismatch"`
	Records           []YearRecord `json:"records"`
	NewRecordsOpening string       `json:"newRecordsOpening"`
}

// YearBalanceRow is a year of the balance overview with its status.
type YearBalanceRow struct {
	_                 struct{}     `description:"Year balance recalculated during validation, with issue count and opening/closing balances in PLN."`
	Year              int          `json:"year" description:"Calendar year this record belongs to (for example 2025), in Europe/Warsaw time." example:"2025" required:"true"`
	OpeningBalance    string       `json:"openingBalance" description:"Balance at the start of the year in PLN as a decimal string; positive means owed by the tenant." example:"45.20" required:"true"`
	CalculatedClosing string       `json:"calculatedClosing" description:"Recalculated closing balance for the year in PLN as a decimal string; positive means the tenant still owes that amount." example:"120.60" required:"true"`
	ClosingMismatch   bool         `json:"closingMismatch" description:"True when the stored closing balance differs from the balance calculated from the year's rows." example:"true" required:"true"`
	IssueCount        int          `json:"issueCount" example:"3" required:"true" description:"How many issues were found for the year; a count, never negative."`
	Status            YearStatus   `json:"status" enum:"ok,warning,error" example:"ok" required:"true" description:"Result of the year's balance check: ok, warning or error."`
	Records           []YearRecord `json:"records" description:"Settlement records parsed from the document, in printout order; empty for an unreadable document." required:"true"`
	NewRecordsOpening string       `json:"newRecordsOpening" description:"Opening balance of the first new record of the year, in PLN as a decimal string; positive means owed by the tenant." example:"45.20" required:"true"`
}
