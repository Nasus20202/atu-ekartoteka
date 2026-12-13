// Package voting holds the pure rules, models and DTOs of association votings.
package voting

import "time"

// Status is the lifecycle stage of a voting.
type Status string

// Voting statuses.
const (
	StatusDraft    Status = "DRAFT"
	StatusActive   Status = "ACTIVE"
	StatusClosed   Status = "CLOSED"
	StatusArchived Status = "ARCHIVED"
)

// Choice is one answer to a question.
type Choice string

// Vote choices.
const (
	ChoiceFor     Choice = "FOR"
	ChoiceAgainst Choice = "AGAINST"
	ChoiceAbstain Choice = "ABSTAIN"
)

// Answers holds one answer per question id.
type Answers map[string]Choice

// BallotAnswers holds the answers of each apartment, by apartment id.
type BallotAnswers map[string]Answers

// QuestionInput is one question as an admin submits it.
type QuestionInput struct {
	Text string `json:"text"`
}

// Input is a voting as an admin submits it, after parsing.
type Input struct {
	HoaID        string
	Title        string
	Description  *string
	EndsAt       *time.Time
	AllowAbstain bool
	Questions    []QuestionInput
}

// AnswerSummary is one question and the answer given, in words.
type AnswerSummary struct {
	Question string `json:"question"`
	Answer   string `json:"answer,omitempty"`
}

// BallotSummary is one apartment's answers in words, as the confirmation email lists them.
type BallotSummary struct {
	Apartment string          `json:"apartment"`
	Answers   []AnswerSummary `json:"answers"`
}

// AccountContact is the e-mail address and name of an account.
type AccountContact struct {
	Email string
	Name  *string
}
