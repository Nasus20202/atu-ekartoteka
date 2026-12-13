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
	ApartmentLabel string       `json:"apartmentLabel"`
	OwnerID        string       `json:"ownerId"`
	Opening        string       `json:"opening"`
	Closing        string       `json:"closing"`
	NextOpening    *string      `json:"nextOpening"`
	Difference     *string      `json:"difference"`
	Status         RecordStatus `json:"status"`
	IsNew          bool         `json:"isNew"`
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
	Year              int          `json:"year"`
	OpeningBalance    string       `json:"openingBalance"`
	CalculatedClosing string       `json:"calculatedClosing"`
	ClosingMismatch   bool         `json:"closingMismatch"`
	IssueCount        int          `json:"issueCount"`
	Status            YearStatus   `json:"status"`
	Records           []YearRecord `json:"records"`
	NewRecordsOpening string       `json:"newRecordsOpening"`
}
