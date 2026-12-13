package voting

// WaitingApartmentDto is an apartment of the tenant that has not voted yet.
type WaitingApartmentDto struct {
	ID    string   `json:"id"`
	Label string   `json:"label"`
	Share *float64 `json:"share"`
}

// TenantDetailDto is a voting as the signed-in tenant sees it.
type TenantDetailDto struct {
	Voting              Dto                   `json:"voting"`
	Open                bool                  `json:"open"`
	OwnedApartmentCount int                   `json:"ownedApartmentCount"`
	WaitingApartments   []WaitingApartmentDto `json:"waitingApartments"`
	OwnBallots          []OwnBallotDto        `json:"ownBallots"`
}

// AdminListDto is the admin's votings with the number in each status.
type AdminListDto struct {
	Votings        []ListItemDto   `json:"votings"`
	CountsByStatus StatusCountsDto `json:"countsByStatus"`
}

// StatusCountsDto counts the votings of each status.
type StatusCountsDto struct {
	Draft    int `json:"DRAFT"`
	Active   int `json:"ACTIVE"`
	Closed   int `json:"CLOSED"`
	Archived int `json:"ARCHIVED"`
}

// AdminDetailDto is a voting with its results and voters, for the admin.
type AdminDetailDto struct {
	Voting                     Dto                 `json:"voting"`
	BallotCount                int                 `json:"ballotCount"`
	ApartmentTotal             int                 `json:"apartmentTotal"`
	TurnoutByApartmentsPercent int                 `json:"turnoutByApartmentsPercent"`
	TurnoutBySharePercent      float64             `json:"turnoutBySharePercent"`
	ParticipatingShare         float64             `json:"participatingShare"`
	TotalShare                 float64             `json:"totalShare"`
	WithoutShareCount          int64               `json:"withoutShareCount"`
	Results                    []QuestionResultDto `json:"results"`
	Ballots                    []VoterDto          `json:"ballots"`
	EligibleVoters             []EligibleVoterDto  `json:"eligibleVoters"`
	MeetingApartments          []ApartmentOption   `json:"meetingApartments"`
}
