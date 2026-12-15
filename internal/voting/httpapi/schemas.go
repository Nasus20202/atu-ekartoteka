package httpapi

import (
	"net/http"
	"reflect"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// Request bodies of the voting operations (wire shapes; the usecase parses
// and validates them further).

type votingInputRequest struct {
	HoaID        string            `json:"hoaId" validate:"required" description:"The association the voting belongs to." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Title        string            `json:"title" validate:"required" description:"The title of the voting shown to voters, for example the budget year it concerns." example:"Budżet na rok 2027" required:"true"`
	Description  *string           `json:"description,omitempty" description:"An optional longer description shown above the questions." example:"Zaliczka na media"`
	EndsAt       *string           `json:"endsAt,omitempty" description:"The deadline as an ISO date-time; null means the voting never closes on its own." example:"2027-01-31T23:59:00Z"`
	AllowAbstain *bool             `json:"allowAbstain,omitempty" description:"Whether the abstain answer is offered; defaults to true." example:"true"`
	Questions    []questionRequest `json:"questions" validate:"required" description:"The questions, at most 20, each with a text." required:"true"`
}

type questionRequest struct {
	Text string `json:"text" validate:"required" description:"The text of the question voters answer." example:"Czy przyjmujecie budżet?" required:"true"`
}

type statusRequest struct {
	Status string `json:"status" validate:"required" binding:"required" description:"The new status: DRAFT, ACTIVE, CLOSED or ARCHIVED." example:"ACTIVE" required:"true"`
}

type notifyRequest struct {
	UserIDs []string `json:"userIds" validate:"required" description:"The accounts to send the voting e-mail to; an empty list notifies every eligible voter." required:"true"`
}

type meetingBallotRequest struct {
	ApartmentID string         `json:"apartmentId" validate:"required" binding:"required" description:"The apartment whose ballot is entered at the meeting." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Answers     voting.Answers `json:"answers" validate:"required" binding:"required" description:"The apartment's answer per question id: FOR, AGAINST or ABSTAIN." example:"{\"q_1\":\"FOR\"}" required:"true"`
}

// voteActionResponse covers both branches of POST /api/votings/:votingId/:action.
type voteActionResponse struct {
	_         struct{} `description:"Answer of the vote-action endpoint: confirmation expiry or the cast ballot count."`
	Ballots   *int     `json:"ballots,omitempty" description:"How many ballots the confirmation cast (confirm branch)." example:"3"`
	VotingID  string   `json:"votingId,omitempty" description:"The voting the ballots belong to (confirm branch)." example:"cmiqi2top0006x0ko1234abcd"`
	ExpiresAt string   `json:"expiresAt,omitempty" description:"When the confirmation link expires (confirmation branch), as an ISO date-time." example:"2027-01-15T10:00:00.000Z"`
}

type adminListQuery struct {
	Hoa    *string `query:"hoa" json:"hoa,omitempty" description:"Only votings of this association id." example:"cmiqi2top0006x0ko1234abcd"`
	Status *string `query:"status" json:"status,omitempty" description:"Only votings in this status: DRAFT, ACTIVE, CLOSED or ARCHIVED." example:"ACTIVE"`
	Sort   *string `query:"sort" json:"sort,omitempty" description:"Sort key: title, hoa, status, questions, ballots, endsAt or createdAt." example:"createdAt"`
	Order  *string `query:"order" json:"order,omitempty" description:"Sort direction: asc or desc." example:"desc"`
}

type meetingApartmentsQuery struct {
	Search *string `query:"search" json:"search,omitempty" description:"Free-text filter over owner and address." example:"Kowalska"`
}

// Path parameters of the voting operations, documented by their tags.
type votingPath struct {
	VotingID string `path:"votingId" description:"The voting id." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
}

type votingActionPath struct {
	VotingID string `path:"votingId" description:"The voting id." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
	Action   string `path:"action" description:"confirmation to request an e-mail link; any other value on the confirm segment confirms the ballot." example:"confirmation"`
}

type votingApartmentPath struct {
	VotingID    string `path:"votingId" description:"The voting id." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
	ApartmentID string `path:"apartmentId" description:"The apartment whose meeting ballot is removed." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
}

type votingTokenPath struct {
	Token string `path:"token" description:"The single-use confirmation token from the e-mail link." example:"cmiqi2top0006x0ko1234abcd"`
}

func registerSchemas(r *httpx.Router) {
	httpx.EnumTypes[reflect.TypeOf(voting.Status(""))] = []string{"DRAFT", "ACTIVE", "CLOSED", "ARCHIVED"}
	httpx.EnumTypes[reflect.TypeOf(voting.SortKey(""))] = []string{"title", "hoa", "status", "questions", "ballots", "endsAt", "createdAt"}
	httpx.EnumTypes[reflect.TypeOf(voting.Choice(""))] = []string{"FOR", "AGAINST", "ABSTAIN"}
	httpx.EnumTypes[reflect.TypeOf(voting.Verdict(""))] = []string{string(voting.VerdictPassed), string(voting.VerdictRejected), string(voting.VerdictOpen)}

	r.RegisterSchema(http.MethodGet, "/api/votings/awaiting", httpx.RouteSchema{
		OperationID: "countAwaitingVotings", Summary: "Count votings awaiting the caller's ballot",
		Description: "Requires a signed-in, approved account (pending or rejected accounts are refused). Answers how many open votings still wait for a ballot of the caller; unapproved accounts get 403.",
		Response:    AwaitingDto{},
		ErrorCodes:  []string{httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/votings", httpx.RouteSchema{
		OperationID: "listTenantVotings", Summary: "List the tenant's votings",
		Description: "Requires a signed-in session. Votings visible to the caller (open ones plus their own closed history), each with the caller's ballot state.",
		Response:    []voting.TenantDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/votings/:votingId", httpx.RouteSchema{
		OperationID: "getTenantVoting", Summary: "Read one voting as a tenant",
		Description: "Requires a signed-in session. The voting with its questions and the caller's ballot state; 404 when the voting is not visible to the caller.",
		Response:    voting.TenantDetailDto{},
		Params:      votingPath{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/votings/:votingId/:action", httpx.RouteSchema{
		OperationID: "voteAction", Summary: "Request a confirmation link or confirm a ballot",
		Description: "Requires a signed-in session. With action=confirmation, e-mails a single-use confirmation link for the submitted answers (rate limited per voting and account; the link expires after three days) and answers its expiry. With the confirm segment (votingId is the token, action the declaration step is not used) it casts the ballot behind an e-mailed link; declared must be true. Answers 404 for an unknown action.",
		Request:     voteActionRequestBody{},
		Response:    voteActionResponse{},
		Params:      votingActionPath{},
		ErrorCodes:  []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/votings/confirm/:token", httpx.RouteSchema{
		OperationID: "resolveVoteLink", Summary: "Resolve an e-mailed confirmation link",
		Description: "Requires a signed-in session. Answers the voting and the confirmed answers behind a single-use link token; opening the link counts as a read, confirming casts the ballot. Expired or unknown tokens get 404.",
		Response:    voting.VoteLink{},
		Params:      votingTokenPath{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/dashboard/votings", httpx.RouteSchema{
		OperationID: "listDashboardVotings", Summary: "List votings for the dashboard",
		Description: "Requires a signed-in session. The same votings as the tenant list, trimmed for the dashboard section.",
		Response:    []voting.TenantDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/admin/votings", httpx.RouteSchema{
		OperationID: "listAdminVotings", Summary: "List votings for administration",
		Description: "Requires a signed-in administrator account. All votings, optionally narrowed by hoa/status query parameters and sorted; answers counts per status alongside the page.",
		Response:    voting.AdminListDto{}, Query: adminListQuery{},
		ErrorCodes: []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/votings", httpx.RouteSchema{
		OperationID: "createVoting", Summary: "Create a voting draft",
		Description: "Requires a signed-in administrator account. Creates a DRAFT voting; questions are validated (1-20, texts required) and the deadline must be in the future when given.",
		Request:     votingInputRequest{}, Response: voting.IDResult{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/admin/votings/:votingId", httpx.RouteSchema{
		OperationID: "getAdminVoting", Summary: "Read a voting for administration",
		Description: "Requires a signed-in administrator account. The voting with per-question results, shares, eligible voters and meeting-ballot apartments.",
		Response:    voting.AdminDetailDto{},
		Params:      votingPath{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPut, "/api/admin/votings/:votingId", httpx.RouteSchema{
		OperationID: "updateVoting", Summary: "Update a voting draft",
		Description: "Requires a signed-in administrator account. Replaces title, description, deadline, abstain flag and questions of a DRAFT voting; answered 409-style as invalid when the voting already left draft (the usecase refuses with 400 invalid).",
		Request:     votingInputRequest{}, Response: voting.IDResult{},
		Params:     votingPath{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/votings/:votingId/status", httpx.RouteSchema{
		OperationID: "changeVotingStatus", Summary: "Change a voting's status",
		Description: "Requires a signed-in administrator account. Moves the voting through DRAFT, ACTIVE, CLOSED and ARCHIVED along the allowed transitions only.",
		Request:     statusRequest{}, Response: voting.StatusResult{},
		Params:     votingPath{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodDelete, "/api/admin/votings/:votingId", httpx.RouteSchema{
		OperationID: "deleteVoting", Summary: "Delete a voting",
		Description: "Requires a signed-in administrator account. Deletes a DRAFT voting with its questions and ballots.",
		Response:    voting.IDResult{},
		Params:      votingPath{},
		ErrorCodes:  []string{httpx.CodeInvalid, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/votings/:votingId/notify", httpx.RouteSchema{
		OperationID: "notifyVoters", Summary: "E-mail voters about a voting",
		Description: "Requires a signed-in administrator account. Sends the voting e-mail to the given accounts (or every eligible voter when userIds is empty) and answers how many were sent or failed. Each send is a separate e-mail; failures do not fail the request.",
		Request:     notifyRequest{}, Response: voting.NotifyResult{},
		Params:     votingPath{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/votings/:votingId/meeting-ballots", httpx.RouteSchema{
		OperationID: "addMeetingBallot", Summary: "Enter a meeting ballot",
		Description: "Requires a signed-in administrator account. Records a ballot cast at the meeting for one apartment; answers every question is required and abstain follows the voting's setting. Re-adding replaces the voter's earlier ballot state per the usecase rules.",
		Request:     meetingBallotRequest{}, Response: voting.IDResult{},
		Params:     votingPath{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodDelete, "/api/admin/votings/:votingId/meeting-ballots/:apartmentId", httpx.RouteSchema{
		OperationID: "removeMeetingBallot", Summary: "Remove a meeting ballot",
		Description: "Requires a signed-in administrator account. Removes the meeting ballot of one apartment.",
		Response:    voting.IDResult{},
		Params:      votingApartmentPath{},
		ErrorCodes:  []string{httpx.CodeInvalid, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/admin/votings/:votingId/apartments", httpx.RouteSchema{
		OperationID: "listMeetingApartments", Summary: "List apartments for meeting ballots",
		Description: "Requires a signed-in administrator account. Apartments that may still receive a meeting ballot for the voting, optionally filtered by the search query parameter.",
		Response:    meetingApartmentsDto{}, Query: meetingApartmentsQuery{},
		Params:     votingPath{},
		ErrorCodes: []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
}

// voteActionRequestBody is the union of the two voteAction branches.
type voteActionRequestBody struct {
	Answers  voting.BallotAnswers `json:"answers,omitempty" description:"Answers by apartment id, then question id (confirmation branch)." example:"{\"apt_1\":{\"q_1\":\"FOR\"}}"`
	Declared *bool                `json:"declared,omitempty" description:"Must be true to cast the ballot (confirm branch)." example:"true"`
}
