package settlements

import (
	"time"

	"github.com/shopspring/decimal"
)

// DocumentType is the template of a printout.
type DocumentType string

// Document types.
const (
	DocumentUtility DocumentType = "utility"
	DocumentAnnual  DocumentType = "annual"
)

// ProblemKind tells why a part of a document could not be read.
type ProblemKind string

// Problem kinds.
const (
	ProblemUnreadable      ProblemKind = "unreadable"
	ProblemUnknownDocument ProblemKind = "unknown-document"
	ProblemUnrecognised    ProblemKind = "unrecognised"
)

// ParseProblem says why a part of a document could not be read; the file
// cannot be imported. Page is nil when it concerns the whole file.
type ParseProblem struct {
	Kind    ProblemKind `json:"kind" enum:"unreadable,unknown-document,unrecognised"`
	Page    *int        `json:"page,omitempty"`
	Message string      `json:"message"`
}

// ParsedDocument is a read printout. Type is nil for a document of neither
// template; then both record lists are empty. OwnerTotals is used by annual
// documents only.
type ParsedDocument struct {
	Type           *DocumentType
	UtilityRecords []ParsedUtilityRecord
	AnnualRecords  []ParsedAnnualRecord
	OwnerTotals    []AnnualOwnerTotal
	Problems       []ParseProblem
}

// ApartmentCandidate is a stored apartment record that a printed record may
// belong to.
type ApartmentCandidate struct {
	ID                      string
	ExternalApartmentID     string
	HomeownersAssociationID string
	Owner                   *string
	Address                 *string
	Building                *string
	Number                  string
	ValidFrom               *time.Time
	ValidTo                 *time.Time
}

// ChargeRow is a stored charge of an apartment.
type ChargeRow struct {
	Period      string
	Description string
	Quantity    decimal.Decimal
	UnitPrice   decimal.Decimal
	TotalAmount decimal.Decimal
}

// CommunityCharges are the charges of one description across a homeowners
// association in one year.
type CommunityCharges struct {
	Description string
	Total       decimal.Decimal
	// Allocated tells whether December has a charge with unit price 1, as
	// allocations do.
	Allocated bool
}

// StoredPeriod is the period of a stored settlement.
type StoredPeriod struct {
	PeriodFrom string `json:"periodFrom"`
	PeriodTo   string `json:"periodTo"`
}

// StoredReading is a stored meter reading with its apartment.
type StoredReading struct {
	SerialNumber        string
	ExternalApartmentID string
	StartDate           string
	StartValue          decimal.Decimal
	EndDate             string
	EndValue            decimal.Decimal
}

// ReplacedPeriods are the stored settlements that a clean import removes
// before it writes.
type ReplacedPeriods struct {
	Type                    DocumentType   `json:"type" enum:"utility,annual"`
	HomeownersAssociationID string         `json:"homeownersAssociationId"`
	Periods                 []StoredPeriod `json:"periods"`
}

// UtilityContent is what makes two utility settlements of a period the same.
type UtilityContent struct {
	PrintedOwner string
	PeriodFrom   string
	PeriodTo     string
	TotalAmount  decimal.Decimal
	Lines        []UtilityLine
	Summaries    []UtilitySummaryRow
	Readings     []MeterRow
}

// AnnualContent is what makes two annual settlements of a period the same;
// the page of an item is not part of it.
type AnnualContent struct {
	PrintedOwner string
	PeriodFrom   string
	PeriodTo     string
	TotalAmount  decimal.Decimal
	Items        []AnnualItem
}
