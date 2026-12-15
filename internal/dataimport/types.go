// Package dataimport holds the models, constants and pure rules of the
// import of the legacy HOA exports (lok, nal_czynsz, pow_czynsz, wplaty, WMB).
// JSON tags are the wire shape the SPA sends and reads.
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
	_       struct{}        `description:"One error entry of a failed import file, with kind, external id and message."`
	Kind    ImportErrorKind `json:"kind" enum:"duplicate-records,balance-mismatch,database,transaction,charge-removal-unconfirmed,missing-files,file-error" example:"duplicate-records" required:"true" description:"Machine-readable kind of the import failure."`
	Message string          `json:"message" example:"Invalid amount on line 12" required:"true" description:"Human-readable explanation of the import failure, in English."`
	Year    *int            `json:"year,omitempty" description:"Calendar year this record belongs to (for example 2025), in Europe/Warsaw time." example:"2025"`
}

// ImportError is an error of a whole batch: a file that could not be read or
// an HOA that could not be imported.
type ImportError struct {
	_       struct{}        `description:"A blocking import error with the file and external id it refers to."`
	Kind    ImportErrorKind `json:"kind" enum:"duplicate-records,balance-mismatch,database,transaction,charge-removal-unconfirmed,missing-files,file-error" example:"duplicate-records" required:"true" description:"Machine-readable kind of the import failure."`
	Message string          `json:"message" example:"Invalid amount on line 12" required:"true" description:"Human-readable explanation of the import failure, in English."`
	Year    *int            `json:"year,omitempty" description:"Calendar year this record belongs to (for example 2025), in Europe/Warsaw time." example:"2025"`
	HoaID   *string         `json:"hoaId,omitempty" description:"cuid2 identifier of the homeowners' association; on admin apartment endpoints it is part of the address and need not equal the apartment's association." example:"cmiqi2top0006x0ko1234abcd"`
	File    *string         `json:"file,omitempty" description:"Name of the export file the error refers to; empty when the error is not tied to one file." example:"lok.txt"`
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
	_                     struct{} `description:"Monthly differing/explained counts of a year validation."`
	Differing             int      `json:"differing" description:"Number of months whose stored and recalculated values differ; a count, never negative." example:"3" required:"true"`
	ExplainedBySettlement int      `json:"explainedBySettlement" example:"3" required:"true" description:"How many of the month's differences the settlement documents explain; a count, never negative."`
}

// ImportWarning is a finding that does not stop the import.
type ImportWarning struct {
	_                   struct{}          `description:"A non-blocking import warning (for example a differing month) with its context."`
	Kind                ImportWarningKind `json:"kind" enum:"line-total,charges-mismatch,opening-balance-file,opening-balance-calculated,charges-removed,skipped-records" example:"line-total" required:"true" description:"Machine-readable kind of the import warning."`
	ApartmentExternalID string            `json:"apartmentExternalId" description:"External identifier of the apartment in the legacy export (the lok key); empty when the record is not matched to an apartment." example:"A-1042" required:"true"`
	Period              *string           `json:"period,omitempty" description:"Accounting period in YYYYMM format (Europe/Warsaw), for example '202501' for January 2025." example:"202501"`
	Year                *int              `json:"year,omitempty" description:"Calendar year this record belongs to (for example 2025), in Europe/Warsaw time." example:"2025"`
	LineNo              *int              `json:"lineNo,omitempty" description:"Line number of the row on the printed settlement (1-based), used to reconcile the import with the printout." example:"3"`
	Difference          *string           `json:"difference,omitempty" description:"Difference between two compared amounts in PLN as a decimal string; positive means the first amount is larger." example:"12.30"`
	Months              *MonthCounts      `json:"months,omitempty" description:"Monthly rows of the year in chronological order (YYYYMM); empty when the year has no rows."`
	Message             string            `json:"message" example:"Invalid amount on line 12" required:"true" description:"Human-readable explanation of the import warning, in English."`
}

// EntityStats counts what an import did with one kind of record.
type EntityStats struct {
	_       struct{} `description:"Per-entity import counts: created, updated, unchanged, deleted and skipped records."`
	Created int      `json:"created" description:"Number of records created by the import or action; a count, never negative." example:"3" required:"true"`
	Updated int      `json:"updated" description:"Number of records updated by the import; a count, never negative." example:"3" required:"true"`
	Skipped int      `json:"skipped" example:"3" required:"true" description:"How many records of this kind the import skipped; a count, never negative."`
	Deleted int      `json:"deleted" description:"Number of records deleted by the import or action; a count, never negative." example:"3" required:"true"`
	Total   int      `json:"total" example:"42" required:"true" description:"How many records of this kind the import read; a count, never negative."`
}

// ChargeRemoval is the charges an import would delete from one HOA, and the
// ones the file keeps.
type ChargeRemoval struct {
	_       struct{} `description:"Stored charges an import would remove, kept for admin confirmation before deletion."`
	Removed int      `json:"removed" description:"Number of stored records removed by the import; a count, never negative." example:"3" required:"true"`
	Kept    int      `json:"kept" description:"Number of stored charges kept by the import; a count, never negative." example:"3" required:"true"`
}

// HOAImportResult is the outcome of one HOA. Errors and Warnings are never
// nil, so they encode as [].
type HOAImportResult struct {
	_                     struct{}          `description:"Result of one legacy-export import: per-entity counts, warnings, errors and year balances."`
	HoaID                 string            `json:"hoaId" description:"cuid2 identifier of the homeowners' association; on admin apartment endpoints it is part of the address and need not equal the apartment's association." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	HoaName               *string           `json:"hoaName,omitempty" description:"Display name of the homeowners' association (for example 'Wspólnota Lipowa'); never empty." example:"Wspólnota Mieszkaniowa Lipowa"`
	Apartments            EntityStats       `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
	Charges               *EntityStats      `json:"charges,omitempty" description:"Charges of the apartment grouped by period (YYYYMM), oldest first; empty when the apartment has no charges."`
	Notifications         *EntityStats      `json:"notifications,omitempty" description:"Dashboard notifications derived from the association's data, newest first; empty when there is nothing to notify about."`
	Payments              *EntityStats      `json:"payments,omitempty" description:"Payments of the apartment, oldest first; empty when the apartment has no payments."`
	Errors                []ImportErrorItem `json:"errors" description:"Errors found while processing, in the order they occurred; empty when there were none." required:"true"`
	Warnings              []ImportWarning   `json:"warnings" description:"Non-blocking findings for this file or document, in the order they occurred; empty when there were none." required:"true"`
	PendingChargeRemoval  *ChargeRemoval    `json:"pendingChargeRemoval,omitempty" description:"Stored charges the import would remove, asking for admin confirmation before anything is deleted; null when nothing would be removed."`
	ApartmentsDataDate    *isotime.Time     `json:"apartmentsDataDate,omitempty" description:"Date (UTC ISO date-time) of the last apartments import for the association; null when apartments were never imported." example:"2025-01-15T10:30:00.000Z"`
	ChargesDataDate       *isotime.Time     `json:"chargesDataDate,omitempty" description:"Date (UTC ISO date-time) of the last charges import for the association; null when charges were never imported." example:"2025-01-15T10:30:00.000Z"`
	NotificationsDataDate *isotime.Time     `json:"notificationsDataDate,omitempty" description:"Date (UTC ISO date-time) of the last notifications import for the association; null when never imported." example:"2025-01-15T10:30:00.000Z"`
	YearBalances          []YearBalanceRow  `json:"yearBalances,omitempty" description:"Per-year balance rows of the import validation, oldest year first; empty when no year was checked."`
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
	_       struct{}           `description:"Results of importing several associations in one request, one entry per association."`
	Success bool               `json:"success" description:"True when the whole batch (or file) was processed without a blocking error." example:"true" required:"true"`
	Results []*HOAImportResult `json:"results" required:"true" description:"Outcome of each validated association, in the order the files were read."`
	Errors  []ImportError      `json:"errors" description:"Errors found while processing, in the order they occurred; empty when there were none." required:"true"`
}
