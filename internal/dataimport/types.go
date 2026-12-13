// Package dataimport holds the models, constants and pure rules of the
// import of the legacy HOA exports (lok, nal_czynsz, pow_czynsz, wplaty, WMB).
// JSON tags follow the objects the old API sent, which the browser reads.
package dataimport

import "github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"

// ImportErrorKind names an import error.
type ImportErrorKind string

// The import error kinds.
const (
	ErrorDuplicateRecords         ImportErrorKind = "duplicate-records"
	ErrorBalanceMismatch          ImportErrorKind = "balance-mismatch"
	ErrorDatabase                 ImportErrorKind = "database"
	ErrorTransaction              ImportErrorKind = "transaction"
	ErrorChargeRemovalUnconfirmed ImportErrorKind = "charge-removal-unconfirmed"
	ErrorMissingFiles             ImportErrorKind = "missing-files"
	ErrorFileError                ImportErrorKind = "file-error"
)

// ImportErrorItem is an error of one HOA; Year is nil when it applies to the
// whole HOA.
type ImportErrorItem struct {
	Kind    ImportErrorKind `json:"kind"`
	Message string          `json:"message"`
	Year    *int            `json:"year,omitempty"`
}

// ImportError is an error of a whole batch: a file that could not be read or
// an HOA that could not be imported.
type ImportError struct {
	Kind    ImportErrorKind `json:"kind"`
	Message string          `json:"message"`
	Year    *int            `json:"year,omitempty"`
	HoaID   *string         `json:"hoaId,omitempty"`
	File    *string         `json:"file,omitempty"`
}

// ImportWarningKind names an import warning.
type ImportWarningKind string

// The import warning kinds.
const (
	WarningLineTotal                ImportWarningKind = "line-total"
	WarningChargesMismatch          ImportWarningKind = "charges-mismatch"
	WarningOpeningBalanceFile       ImportWarningKind = "opening-balance-file"
	WarningOpeningBalanceCalculated ImportWarningKind = "opening-balance-calculated"
	WarningChargesRemoved           ImportWarningKind = "charges-removed"
	WarningSkippedRecords           ImportWarningKind = "skipped-records"
)

// MonthCounts are the differing months of a charges mismatch and how many of
// them the settlement lines explain.
type MonthCounts struct {
	Differing             int `json:"differing"`
	ExplainedBySettlement int `json:"explainedBySettlement"`
}

// ImportWarning is a finding that does not stop the import.
type ImportWarning struct {
	Kind                ImportWarningKind `json:"kind"`
	ApartmentExternalID string            `json:"apartmentExternalId"`
	Period              *string           `json:"period,omitempty"`
	Year                *int              `json:"year,omitempty"`
	LineNo              *int              `json:"lineNo,omitempty"`
	Difference          *string           `json:"difference,omitempty"`
	Months              *MonthCounts      `json:"months,omitempty"`
	Message             string            `json:"message"`
}

// EntityStats counts what an import did with one kind of record.
type EntityStats struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
	Deleted int `json:"deleted"`
	Total   int `json:"total"`
}

// ChargeRemoval is the charges an import would delete from one HOA, and the
// ones the file keeps.
type ChargeRemoval struct {
	Removed int `json:"removed"`
	Kept    int `json:"kept"`
}

// HOAImportResult is the outcome of one HOA. Errors and Warnings are never
// nil, so they encode as [].
type HOAImportResult struct {
	HoaID                 string            `json:"hoaId"`
	HoaName               *string           `json:"hoaName,omitempty"`
	Apartments            EntityStats       `json:"apartments"`
	Charges               *EntityStats      `json:"charges,omitempty"`
	Notifications         *EntityStats      `json:"notifications,omitempty"`
	Payments              *EntityStats      `json:"payments,omitempty"`
	Errors                []ImportErrorItem `json:"errors"`
	Warnings              []ImportWarning   `json:"warnings"`
	PendingChargeRemoval  *ChargeRemoval    `json:"pendingChargeRemoval,omitempty"`
	ApartmentsDataDate    *isotime.Time     `json:"apartmentsDataDate,omitempty"`
	ChargesDataDate       *isotime.Time     `json:"chargesDataDate,omitempty"`
	NotificationsDataDate *isotime.Time     `json:"notificationsDataDate,omitempty"`
	YearBalances          []YearBalanceRow  `json:"yearBalances,omitempty"`
}

// NewHOAImportResult is the empty result an HOA starts with.
func NewHOAImportResult(hoaID string) *HOAImportResult {
	return &HOAImportResult{
		HoaID:    hoaID,
		Errors:   []ImportErrorItem{},
		Warnings: []ImportWarning{},
	}
}

// BatchImportResult is the response of an import or a database validation.
type BatchImportResult struct {
	Success bool               `json:"success"`
	Results []*HOAImportResult `json:"results"`
	Errors  []ImportError      `json:"errors"`
}
