package voting

// ChoiceCounts counts the ballots per answer.
type ChoiceCounts struct {
	For     int `json:"FOR"`
	Against int `json:"AGAINST"`
	Abstain int `json:"ABSTAIN"`
}

// ChoiceShares sums the udziały per answer.
type ChoiceShares struct {
	For     float64 `json:"FOR"`
	Against float64 `json:"AGAINST"`
	Abstain float64 `json:"ABSTAIN"`
}

// QuestionResultDto is the result of one question.
type QuestionResultDto struct {
	QuestionID string       `json:"questionId"`
	Text       string       `json:"text"`
	Counts     ChoiceCounts `json:"counts"`
	Total      int          `json:"total"`
	// Shares is the udział (ratio of the whole) of the apartments that chose each answer.
	Shares ChoiceShares `json:"shares"`
	// TotalShare is the udział of all active apartments of the association.
	TotalShare float64 `json:"totalShare"`
	// Passed: more than half of the association's udział voted FOR; votes are final, so this stays.
	Passed bool `json:"passed"`
	// CanStillPass: FOR could still reach a majority if the missing apartments voted for it.
	CanStillPass bool `json:"canStillPass"`
}

// VoteCountRow is a grouped count of ballots.
type VoteCountRow struct {
	QuestionID string
	Choice     Choice
	Count      int
}

// ShareRow is a grouped sum of udziały.
type ShareRow struct {
	QuestionID string
	Choice     Choice
	Share      float64
}

// ToQuestionResults folds the grouped counts and udziały into one result per question, in question order.
func ToQuestionResults(questions []QuestionDto, rows []VoteCountRow, shareRows []ShareRow, totalShare float64) []QuestionResultDto {
	results := make([]QuestionResultDto, 0, len(questions))
	for _, question := range questions {
		var counts ChoiceCounts
		var shares ChoiceShares
		for _, row := range rows {
			if row.QuestionID != question.ID {
				continue
			}
			switch row.Choice {
			case ChoiceFor:
				counts.For += row.Count
			case ChoiceAgainst:
				counts.Against += row.Count
			case ChoiceAbstain:
				counts.Abstain += row.Count
			}
		}
		for _, row := range shareRows {
			if row.QuestionID != question.ID {
				continue
			}
			switch row.Choice {
			case ChoiceFor:
				shares.For += row.Share
			case ChoiceAgainst:
				shares.Against += row.Share
			case ChoiceAbstain:
				shares.Abstain += row.Share
			}
		}
		results = append(results, QuestionResultDto{
			QuestionID:   question.ID,
			Text:         question.Text,
			Counts:       counts,
			Total:        counts.For + counts.Against + counts.Abstain,
			Shares:       shares,
			TotalShare:   totalShare,
			Passed:       IsMajority(shares.For, totalShare),
			CanStillPass: CanStillPass(shares.Against, shares.Abstain, totalShare),
		})
	}
	return results
}
