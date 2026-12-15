package voting

// WaitingApartmentDto is an apartment of the tenant that has not voted yet.
type WaitingApartmentDto struct {
	_     struct{} `description:"Apartment still owing a ballot in the voting, with its share."`
	ID    string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Label string   `json:"label" description:"Human-readable label (address or meter name) shown in lists and pickers; never empty." example:"Lipowa 5/1" required:"true"`
	Share *float64 `json:"share" description:"Apartment's share in the community as a fraction between 0 and 1 (numerator/denominator); null when the denominator is zero or unknown." example:"0.0423" required:"true"`
}

// TenantDetailDto is a voting as the signed-in tenant sees it.
type TenantDetailDto struct {
	_                   struct{}              `description:"Tenant view of one voting: questions, the caller's ballot state and turnout counts."`
	Voting              Dto                   `json:"voting" description:"The voting this section belongs to; see the voting schema for its fields." required:"true"`
	Open                bool                  `json:"open" example:"true" required:"true" description:"Whether the voting is still open for the caller's ballot."`
	OwnedApartmentCount int                   `json:"ownedApartmentCount" example:"3" required:"true" description:"How many of the caller's apartments may vote in the voting; a count, never negative."`
	WaitingApartments   []WaitingApartmentDto `json:"waitingApartments" description:"Apartments that still owe a ballot in the voting, ordered by address; empty when every eligible apartment voted." required:"true"`
	OwnBallots          []OwnBallotDto        `json:"ownBallots" required:"true" description:"The caller's own ballots in the voting, one per apartment; empty when none were cast."`
}

// AdminListDto is the admin's votings with the number in each status.
type AdminListDto struct {
	_              struct{}        `description:"Admin list of votings with per-status counts and the page of votings."`
	Votings        []ListItemDto   `json:"votings" description:"Votings on this page, ordered as requested; empty when none match." required:"true"`
	CountsByStatus StatusCountsDto `json:"countsByStatus" description:"Number of votings per status (DRAFT, ACTIVE, CLOSED, ARCHIVED); see StatusCounts." required:"true"`
}

// StatusCountsDto counts the votings of each status.
type StatusCountsDto struct {
	_        struct{} `description:"Number of votings per status (DRAFT, ACTIVE, CLOSED, ARCHIVED)."`
	Draft    int      `json:"DRAFT" description:"Votings in the DRAFT status; a count, never negative." example:"3" required:"true"`
	Active   int      `json:"ACTIVE" description:"Votings currently in the ACTIVE status; a count, never negative." example:"3" required:"true"`
	Closed   int      `json:"CLOSED" description:"Votings in the CLOSED status; a count, never negative." example:"3" required:"true"`
	Archived int      `json:"ARCHIVED" description:"Votings in the ARCHIVED status; a count, never negative." example:"3" required:"true"`
}

// AdminDetailDto is a voting with its results and voters, for the admin.
type AdminDetailDto struct {
	_                          struct{}            `description:"Admin view of one voting: questions with results, shares, eligible voters and meeting-ballot apartments."`
	Voting                     Dto                 `json:"voting" description:"The voting this section belongs to; see the voting schema for its fields." required:"true"`
	BallotCount                int                 `json:"ballotCount" description:"Number of ballots cast in the voting (or for the question); a count, never negative." example:"3" required:"true"`
	ApartmentTotal             int                 `json:"apartmentTotal" description:"Total number of apartments in the voting's association; a count, never negative." example:"3" required:"true"`
	TurnoutByApartmentsPercent int                 `json:"turnoutByApartmentsPercent" example:"62" required:"true" description:"Share of the voting apartments that cast a ballot, in percent from 0 to 100."`
	TurnoutBySharePercent      float64             `json:"turnoutBySharePercent" example:"62.5" required:"true" description:"Share of the voting ownership (apartment shares) that cast a ballot, in percent from 0 to 100."`
	ParticipatingShare         float64             `json:"participatingShare" description:"Fraction (0-1) of the total community share that participated in the voting." example:"0.6125" required:"true"`
	TotalShare                 float64             `json:"totalShare" description:"Total share (fraction) behind the cast ballots of the question, between 0 and 1." example:"0.6125" required:"true"`
	WithoutShareCount          int64               `json:"withoutShareCount" description:"Number of ballots cast by apartments without a share (denominator zero), counted separately from share turnout." example:"3" required:"true"`
	SharesAddUp                bool                `json:"sharesAddUp" description:"True when the udziały of the association add up to the whole, up to rounding; false shows the warning about one vote per owner." example:"true" required:"true"`
	Results                    []QuestionResultDto `json:"results" required:"true" description:"Per-question results of the voting: the count and share of each answer."`
	Ballots                    []VoterDto          `json:"ballots" required:"true" description:"Ballots cast in the voting, one entry per apartment; empty while none were cast."`
	EligibleVoters             []EligibleVoterDto  `json:"eligibleVoters" description:"Voters entitled to ballot because they own an apartment assigned to an account; see Voter." required:"true"`
	MeetingApartments          []ApartmentOption   `json:"meetingApartments" description:"Apartments for which a meeting ballot may be recorded, with their ballot state; see WaitingApartment." required:"true"`
}
