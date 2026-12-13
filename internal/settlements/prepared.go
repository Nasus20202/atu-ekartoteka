package settlements

import "github.com/shopspring/decimal"

// ImportOptions are the choices of an import.
type ImportOptions struct {
	// CleanImport first removes the stored settlements of the same kind and
	// periods.
	CleanImport bool `json:"cleanImport"`
	// SkipValidation reports the findings of the checks as warnings.
	SkipValidation bool `json:"skipValidation"`
}

// StandardImport is a checked import that keeps what is stored.
var StandardImport = ImportOptions{}

// Upload is a decompressed uploaded file.
type Upload struct {
	FileName string
	Data     []byte
}

// SettlementRecord is a parsed record of either kind: exactly one of Utility
// and Annual is set, as Type says.
type SettlementRecord struct {
	Type    DocumentType
	Utility *ParsedUtilityRecord
	Annual  *ParsedAnnualRecord
}

// Header is what both kinds of record have in common.
type Header struct {
	PrintedOwner string
	PeriodFrom   string
	PeriodTo     string
	IssuedOn     string
}

// Header returns the shared fields of the record.
func (r SettlementRecord) Header() Header {
	if r.Utility != nil {
		u := r.Utility
		return Header{u.PrintedOwner, u.PeriodFrom, u.PeriodTo, u.IssuedOn}
	}
	a := r.Annual
	return Header{a.PrintedOwner, a.PeriodFrom, a.PeriodTo, a.IssuedOn}
}

// TotalAmount is the printed total of the record.
func (r SettlementRecord) TotalAmount() decimal.Decimal {
	if r.Utility != nil {
		return r.Utility.TotalAmount
	}
	return r.Annual.TotalAmount
}

// MatchedRecord is a record with the apartment it was matched to.
type MatchedRecord struct {
	SettlementRecord
	// ApartmentLabel is the apartment as the file names it.
	ApartmentLabel string
	// Apartment is nil when no single apartment record could be chosen.
	Apartment *ApartmentCandidate
	// Annotated is set when the owner name differs by an annotation, which
	// the admin must accept.
	Annotated bool
	Issues    []Issue
}

// PreparedFile is a file that has been read and matched, before the checks
// against data.
type PreparedFile struct {
	FileName     string
	DocumentType *DocumentType
	Records      []*MatchedRecord
	// Issues belong to the file and not to one record.
	Issues []Issue
}

// RecordStatus is what an import does with a checked record.
type RecordStatus string

// Record statuses.
const (
	StatusNew       RecordStatus = "new"
	StatusChanged   RecordStatus = "changed"
	StatusUnchanged RecordStatus = "unchanged"
	StatusBlocked   RecordStatus = "blocked"
)

// ConfirmationReason is what the admin must confirm before a record is
// written.
type ConfirmationReason string

// Confirmation reasons.
const (
	ConfirmOwnerAnnotation ConfirmationReason = "owner-annotation"
	ConfirmReplace         ConfirmationReason = "replace"
)

// CheckedRecord is a matched record after the checks.
type CheckedRecord struct {
	MatchedRecord
	// Key identifies the apartment, period and content that were checked.
	Key           string
	Status        RecordStatus
	Confirmations []ConfirmationReason
}

// CheckedFile is a prepared file whose records were checked.
type CheckedFile struct {
	FileName     string
	DocumentType *DocumentType
	Records      []CheckedRecord
	Issues       []Issue
}
