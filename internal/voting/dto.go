package voting

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

const unknownOwner = "Brak danych o właścicielu"

// QuestionDto is a question of a voting.
type QuestionDto struct {
	_        struct{} `description:"One voting question with its 1-based position and text."`
	ID       string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Position int      `json:"position" description:"1-based position of the question within the voting, in display order." example:"3" required:"true"`
	Text     string   `json:"text" example:"Czy przyjmujecie budżet na 2026 rok?" required:"true" description:"The text of the question the voters answer."`
}

// HoaRef names an association.
type HoaRef struct {
	ID   string
	Name string
}

// ListItemSource is a voting row of the admin list.
type ListItemSource struct {
	ID            string
	Title         string
	Status        Status
	EndsAt        *time.Time
	CreatedAt     time.Time
	Hoa           HoaRef
	QuestionCount int
	BallotCount   int
}

// ListItemDto is a voting row of the admin list.
type ListItemDto struct {
	ID            string        `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Title         string        `json:"title" description:"Title of the voting or of the settlement line item; never empty in a complete record." example:"Budżet wspólnoty na 2026 rok" required:"true"`
	Status        Status        `json:"status" enum:"DRAFT,ACTIVE,CLOSED,ARCHIVED" example:"ACTIVE" required:"true" description:"Status of the voting: DRAFT, ACTIVE, CLOSED or ARCHIVED."`
	EndsAt        *isotime.Time `json:"endsAt" example:"2025-01-15T10:30:00.000Z" required:"true" description:"Deadline of the voting as an ISO date-time; null when it never closes on its own."`
	CreatedAt     isotime.Time  `json:"createdAt" description:"Creation date-time of the record in UTC (ISO 8601 with milliseconds); never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	HoaID         string        `json:"hoaId" description:"cuid2 identifier of the homeowners' association; on admin apartment endpoints it is part of the address and need not equal the apartment's association." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	HoaName       string        `json:"hoaName" description:"Display name of the homeowners' association (for example 'Wspólnota Lipowa'); never empty." example:"Wspólnota Mieszkaniowa Lipowa" required:"true"`
	QuestionCount int           `json:"questionCount" description:"Number of questions in the voting; a count, never negative." example:"3" required:"true"`
	BallotCount   int           `json:"ballotCount" description:"Number of ballots cast in the voting (or for the question); a count, never negative." example:"3" required:"true"`
}

// ToListItemDto maps a voting row of the admin list.
func ToListItemDto(voting ListItemSource) ListItemDto {
	return ListItemDto{
		ID:            voting.ID,
		Title:         voting.Title,
		Status:        voting.Status,
		EndsAt:        isotime.Ptr(voting.EndsAt),
		CreatedAt:     isotime.Time(voting.CreatedAt),
		HoaID:         voting.Hoa.ID,
		HoaName:       voting.Hoa.Name,
		QuestionCount: voting.QuestionCount,
		BallotCount:   voting.BallotCount,
	}
}

// Source is a voting with its association and questions.
type Source struct {
	ID           string
	Title        string
	Description  *string
	Status       Status
	EndsAt       *time.Time
	AllowAbstain bool
	Hoa          HoaRef
	Questions    []QuestionDto
}

// Dto is a voting as the browser receives it.
type Dto struct {
	ID           string        `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Title        string        `json:"title" description:"Title of the voting or of the settlement line item; never empty in a complete record." example:"Budżet wspólnoty na 2026 rok" required:"true"`
	Description  *string       `json:"description" example:"Zaliczka na media" required:"true" description:"An optional longer description shown above the questions; null when none is set."`
	Status       Status        `json:"status" enum:"DRAFT,ACTIVE,CLOSED,ARCHIVED" example:"ACTIVE" required:"true" description:"Status of the voting: DRAFT, ACTIVE, CLOSED or ARCHIVED."`
	EndsAt       *isotime.Time `json:"endsAt" example:"2025-01-15T10:30:00.000Z" required:"true" description:"Deadline of the voting as an ISO date-time; null when it never closes on its own."`
	AllowAbstain bool          `json:"allowAbstain" example:"true" required:"true" description:"Whether the abstain answer is offered to the voters; defaults to true."`
	HoaID        string        `json:"hoaId" description:"cuid2 identifier of the homeowners' association; on admin apartment endpoints it is part of the address and need not equal the apartment's association." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	HoaName      string        `json:"hoaName" description:"Display name of the homeowners' association (for example 'Wspólnota Lipowa'); never empty." example:"Wspólnota Mieszkaniowa Lipowa" required:"true"`
	Questions    []QuestionDto `json:"questions" required:"true" description:"The questions the voters answer, in display order."`
}

// ToDto maps a voting.
func ToDto(voting Source) Dto {
	questions := make([]QuestionDto, len(voting.Questions))
	copy(questions, voting.Questions)
	return Dto{
		ID:           voting.ID,
		Title:        voting.Title,
		Description:  voting.Description,
		Status:       voting.Status,
		EndsAt:       isotime.Ptr(voting.EndsAt),
		AllowAbstain: voting.AllowAbstain,
		HoaID:        voting.Hoa.ID,
		HoaName:      voting.Hoa.Name,
		Questions:    questions,
	}
}
