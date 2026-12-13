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
	Kind                IssueKind `json:"kind"`
	Severity            Severity  `json:"severity"`
	FileName            string    `json:"fileName"`
	Page                *int      `json:"page,omitempty"`
	ApartmentExternalID *string   `json:"apartmentExternalId,omitempty"`
	Message             string    `json:"message"`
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
