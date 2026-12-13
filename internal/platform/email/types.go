// Package email builds and sends the transactional e-mails of the application.
package email

// Type is the kind of an e-mail; the values are the metric attribute values.
type Type string

// Types of e-mail, recorded as the "type" attribute of the metric.
const (
	TypeVerification       Type = "verification"
	TypePasswordReset      Type = "password_reset"
	TypeAccountApproved    Type = "account_approved"
	TypeAccountActivation  Type = "account_activation"
	TypeAdminNotification  Type = "admin_notification"
	TypeVoteConfirmation   Type = "vote_confirmation"
	TypeVotingNotification Type = "voting_notification"
	TypeOther              Type = "other"
)

// Outcome is the result attribute of the e-mail metric.
type Outcome string

// Outcomes of a send attempt, recorded as the "result" attribute of the metric.
const (
	OutcomeSuccess Outcome = "success"
	OutcomeFailure Outcome = "failure"
	OutcomeSkipped Outcome = "skipped"
)

// Recorder receives one measurement per send attempt.
type Recorder interface {
	RecordSent(emailType Type, result Outcome)
}

// Content is a rendered message body.
type Content struct {
	Subject string
	HTML    string
	Text    string
}

// Message is a Content addressed to one recipient.
type Message struct {
	Type Type
	To   string
	Content
}

// Delivery tells what happened to a message that did not fail.
type Delivery string

// Deliveries of a send that did not fail.
const (
	DeliverySent    Delivery = "sent"
	DeliverySkipped Delivery = "skipped"
)

// Reason tells why a send failed.
type Reason string

// ReasonSendFailed is the only failure: the message could not be built or sent.
const ReasonSendFailed Reason = "send-failed"

// Result is the outcome of one send: a failure is a value, never a panic.
type Result struct {
	OK       bool
	Delivery Delivery
	Reason   Reason
}

var (
	resultSent    = Result{OK: true, Delivery: DeliverySent}
	resultSkipped = Result{OK: true, Delivery: DeliverySkipped}
	resultFailed  = Result{Reason: ReasonSendFailed}
)
