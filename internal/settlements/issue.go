package settlements

// IssueKind classifies a finding.
type IssueKind string

// Issue kinds.
const (
	IssueUnreadable      IssueKind = "unreadable"
	IssueUnknownDocument IssueKind = "unknown-document"
	IssueUnrecognised    IssueKind = "unrecognised"
	IssueDuplicate       IssueKind = "duplicate"
	IssueMatch           IssueKind = "match"
	IssueInconsistent    IssueKind = "inconsistent"
	IssueUnstorable      IssueKind = "unstorable"
	IssueAborted         IssueKind = "aborted"
	IssueRounding        IssueKind = "rounding"
	IssueMeterBilled     IssueKind = "meter-billed"
	IssueUngrouped       IssueKind = "ungrouped"
	IssueCharges         IssueKind = "charges"
	IssueNotVerified     IssueKind = "not-verified"
	IssueCommunity       IssueKind = "community"
	IssueOverlap         IssueKind = "overlap"
	IssueContinuity      IssueKind = "continuity"
	IssueSerial          IssueKind = "serial"
	IssueOwnerPeriod     IssueKind = "owner-period"
	IssueConfirmation    IssueKind = "confirmation"
	IssueDatabase        IssueKind = "database"
)

// Severity tells whether a finding blocks the import.
type Severity string

// Severities.
const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Issue is a finding about a file or a record. Page and
// ApartmentExternalID are omitted from JSON when unknown.
type Issue struct {
	_                   struct{}  `description:"One finding (error or warning) of a settlement preview or import, with the apartment it refers to."`
	Kind                IssueKind `json:"kind" enum:"unreadable,unknown-document,unrecognised,duplicate,match,inconsistent,unstorable,aborted,rounding,meter-billed,ungrouped,charges,not-verified,community,overlap,continuity,serial,owner-period,confirmation,database" example:"unreadable" required:"true" description:"Machine-readable kind of the issue found in the settlement printout."`
	Severity            Severity  `json:"severity" enum:"error,warning" description:"Severity of the finding: error blocks the settlement import, warning is only reported." example:"error" required:"true"`
	FileName            string    `json:"fileName" description:"Name of the uploaded printout file, for example 'rozliczenie-2025.pdf'." example:"rozliczenie-2025.pdf" required:"true"`
	Page                *int      `json:"page,omitempty" example:"1" description:"The printout page the issue was found on; null when unknown."`
	ApartmentExternalID *string   `json:"apartmentExternalId,omitempty" description:"External identifier of the apartment in the legacy export (the lok key); empty when the record is not matched to an apartment." example:"A-1042"`
	Message             string    `json:"message" example:"Invalid amount on line 12" required:"true" description:"Human-readable explanation of the issue, in English."`
}

// alwaysBlocking are the kinds without which a record cannot be read,
// assigned to an apartment or stored.
var alwaysBlocking = map[IssueKind]bool{
	IssueUnreadable:      true,
	IssueUnknownDocument: true,
	IssueUnrecognised:    true,
	IssueMatch:           true,
	IssueDuplicate:       true,
	IssueUnstorable:      true,
}

// RelaxIssues returns the findings of an import without validation: its
// checks only warn.
func RelaxIssues(issues []Issue) []Issue {
	out := make([]Issue, len(issues))
	for i, issue := range issues {
		if !alwaysBlocking[issue.Kind] {
			issue.Severity = SeverityWarning
		}
		out[i] = issue
	}
	return out
}

// IntPtr returns a pointer to the value, for optional pages.
func IntPtr(v int) *int { return &v }

// StringPtr returns a pointer to the value.
func StringPtr(v string) *string { return &v }
