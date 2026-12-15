package voting

// IDResult is the id of a created or changed voting.
type IDResult struct {
	_  struct{} `description:"Result carrying only the created record's cuid2 id."`
	ID string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
}

// StatusResult is the new status of a voting.
type StatusResult struct {
	Status Status `json:"status" enum:"DRAFT,ACTIVE,CLOSED,ARCHIVED" example:"ACTIVE" required:"true" description:"The voting's status after the change: DRAFT, ACTIVE, CLOSED or ARCHIVED."`
}

// NotifyResult counts the sent and failed notifications.
type NotifyResult struct {
	_      struct{} `description:"Counts of a voting notification run: sent and failed e-mails."`
	Sent   int      `json:"sent" description:"Number of e-mails successfully sent; a count, never negative." example:"3" required:"true"`
	Failed int      `json:"failed" description:"Number of e-mails (or items) that failed to send; a count, never negative." example:"3" required:"true"`
}
