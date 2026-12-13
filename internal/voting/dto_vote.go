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
	ApartmentID string  `json:"apartmentId"`
	Apartment   string  `json:"apartment"`
	Answers     Answers `json:"answers"`
}

// VoteLink is a usable confirmation link: its voting and answered ballots.
type VoteLink struct {
	Voting  Dto          `json:"voting"`
	Ballots []LinkBallot `json:"ballots"`
}
