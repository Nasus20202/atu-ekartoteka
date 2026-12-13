package voting

import "github.com/nasus20202/atu-ekartoteka/internal/shared/labels"

// BallotApartment is an apartment that votes, with the parts of its label.
type BallotApartment struct {
	ID        string
	Apartment labels.Apartment
}

// QuestionText is a question with its id.
type QuestionText struct {
	ID   string
	Text string
}

// ToEmailBallots lists the answers of each voting apartment, in words, for the confirmation email.
func ToEmailBallots(apartments []BallotApartment, questions []QuestionText, answers BallotAnswers) []BallotSummary {
	summaries := []BallotSummary{}
	for _, apartment := range apartments {
		apartmentAnswers, voted := answers[apartment.ID]
		if !voted {
			continue
		}
		summary := BallotSummary{
			Apartment: labels.FormatApartment(apartment.Apartment),
			Answers:   make([]AnswerSummary, 0, len(questions)),
		}
		for _, question := range questions {
			summary.Answers = append(summary.Answers, AnswerSummary{
				Question: question.Text,
				Answer:   ChoiceLabels[apartmentAnswers[question.ID]],
			})
		}
		summaries = append(summaries, summary)
	}
	return summaries
}
