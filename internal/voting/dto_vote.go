package voting

import "github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"

// ConfirmationRequested is the answer after a confirmation link was sent.
type ConfirmationRequested struct {
	ExpiresAt isotime.Time `json:"expiresAt"`
}

// ConfirmResult is the answer after a ballot was cast from a link.
type ConfirmResult struct {
	Ballots  int    `json:"ballots"`
	VotingID string `json:"votingId"`
}

// LinkBallot is one apartment's confirmed answers, as the confirmation page
// shows them.
type LinkBallot struct {
	_           struct{} `description:"Ballot cast through a confirmation link, with answers per question."`
	ApartmentID string   `json:"apartmentId" description:"cuid2 identifier of the apartment this record belongs to; always the caller's own apartment on tenant endpoints." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Apartment   string   `json:"apartment" example:"Lipowa 5/1" required:"true" description:"The apartment the ballot is cast for, shown as its address."`
	Answers     Answers  `json:"answers" required:"true" description:"The answers the confirmation link casts, by apartment id and then question id."`
}

// VoteLink is a usable confirmation link: its voting and answered ballots.
type VoteLink struct {
	_       struct{}     `description:"Answer behind an e-mailed confirmation link: the voting, confirmed answers and cast ballots."`
	Voting  Dto          `json:"voting" description:"The voting this section belongs to; see the voting schema for its fields." required:"true"`
	Ballots []LinkBallot `json:"ballots" required:"true" description:"The ballots the confirmation link casts, one per apartment."`
}
