package voting

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

const unknownOwner = "Brak danych o właścicielu"

// QuestionDto is a question of a voting.
type QuestionDto struct {
	ID       string `json:"id"`
	Position int    `json:"position"`
	Text     string `json:"text"`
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
	ID            string        `json:"id"`
	Title         string        `json:"title"`
	Status        Status        `json:"status"`
	EndsAt        *isotime.Time `json:"endsAt"`
	CreatedAt     isotime.Time  `json:"createdAt"`
	HoaID         string        `json:"hoaId"`
	HoaName       string        `json:"hoaName"`
	QuestionCount int           `json:"questionCount"`
	BallotCount   int           `json:"ballotCount"`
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
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Description  *string       `json:"description"`
	Status       Status        `json:"status"`
	EndsAt       *isotime.Time `json:"endsAt"`
	AllowAbstain bool          `json:"allowAbstain"`
	HoaID        string        `json:"hoaId"`
	HoaName      string        `json:"hoaName"`
	Questions    []QuestionDto `json:"questions"`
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
