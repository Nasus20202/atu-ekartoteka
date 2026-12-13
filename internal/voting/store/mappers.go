package store

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

func ms(value time.Time) time.Time { return value.Truncate(time.Millisecond) }

func apartmentOf(address, building *string, number string) labels.Apartment {
	return labels.Apartment{Address: address, Building: building, Number: number}
}

func questionsOf(rows []ListVotingQuestionsRow) []voting.QuestionDto {
	questions := make([]voting.QuestionDto, len(rows))
	for i, row := range rows {
		questions[i] = voting.QuestionDto{ID: row.ID, Position: int(row.Position), Text: row.Text}
	}
	return questions
}

// voterApartmentInfo maps one apartment row (of either votable query) to the
// tenant's votable-apartment info.
func voterApartmentInfo(id string, address, building *string, number string, share *float64) VoterApartmentInfo {
	return VoterApartmentInfo{
		ID:        id,
		Apartment: apartmentOf(address, building, number),
		Share:     share,
	}
}

func statusTexts(statuses []voting.Status) []string {
	texts := make([]string, len(statuses))
	for i, status := range statuses {
		texts[i] = string(status)
	}
	return texts
}
