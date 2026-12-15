package voting

// ChoiceCounts counts the ballots per answer.
type ChoiceCounts struct {
	_       struct{} `description:"Ballot counts per answer of a question: Za, Przeciw, Wstrzymał(a) się."`
	For     int      `json:"FOR" description:"Ballots counted as 'Za' (for) for this question; a count, never negative." example:"3" required:"true"`
	Against int      `json:"AGAINST" description:"Ballots counted as 'Przeciw' (against) for this question; a count, never negative." example:"3" required:"true"`
	Abstain int      `json:"ABSTAIN" description:"Ballots counted as 'Wstrzymał(a) się' (abstain) for this question; a count, never negative." example:"3" required:"true"`
}

// ChoiceShares sums the udziały per answer.
type ChoiceShares struct {
	_       struct{} `description:"Ballot shares per answer of a question, as fractions of the total share."`
	For     float64  `json:"FOR" description:"Ballots counted as 'Za' (for) for this question; a count, never negative." example:"0.0423" required:"true"`
	Against float64  `json:"AGAINST" description:"Ballots counted as 'Przeciw' (against) for this question; a count, never negative." example:"0.0423" required:"true"`
	Abstain float64  `json:"ABSTAIN" description:"Ballots counted as 'Wstrzymał(a) się' (abstain) for this question; a count, never negative." example:"0.0423" required:"true"`
}

// QuestionResultDto is the result of one question.
type QuestionResultDto struct {
	_          struct{}     `description:"Per-question result: ballot counts per answer, shares and whether it passed."`
	QuestionID string       `json:"questionId" description:"cuid2 identifier of the voting question this result belongs to." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Text       string       `json:"text" example:"Czy przyjmujecie budżet na 2026 rok?" required:"true" description:"The text of the question the results belong to."`
	Counts     ChoiceCounts `json:"counts" description:"Ballot counts per answer (Za / Przeciw / Wstrzymał(a) się) for the question; see ChoiceCounts." required:"true"`
	Total      int          `json:"total" example:"42" required:"true" description:"How many ballots answered the question; a count, never negative."`
	// Shares is the udział (ratio of the whole) of the apartments that chose each answer.
	Shares ChoiceShares `json:"shares" description:"Per-question ballot shares (for/against/abstain) as fractions of the total share; see ChoiceShares." required:"true"`
	// TotalShare is the udział of all active apartments of the association.
	TotalShare float64 `json:"totalShare" description:"Share (fraction 0-1) of all ballots cast for this question." example:"0.6125" required:"true"`
	// Passed: more than half of the association's udział voted FOR; votes are final, so this stays.
	Passed bool `json:"passed" description:"True when the question passed under the voting rules (majority of cast ballots, or of all shares when the rules require it)." example:"true" required:"true"`
	// CanStillPass: FOR could still reach a majority if the missing apartments voted for it.
	CanStillPass bool `json:"canStillPass" description:"True when the ballots cast so far do not yet make the outcome mathematically certain." example:"true" required:"true"`
	// Verdict is decided here, so every screen shows the same outcome.
	Verdict Verdict `json:"verdict" description:"Outcome of the question: PASSED (carried), REJECTED (not carried) or OPEN (still being voted on)." example:"PASSED" required:"true"`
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
// decided is true once the voting is no longer ACTIVE, when an open question is no longer open.
func ToQuestionResults(questions []QuestionDto, rows []VoteCountRow, shareRows []ShareRow, totalShare float64, decided bool) []QuestionResultDto {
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
		passed := IsMajority(shares.For, totalShare)
		canStillPass := CanStillPass(shares.Against, shares.Abstain, totalShare)
		results = append(results, QuestionResultDto{
			QuestionID:   question.ID,
			Text:         question.Text,
			Counts:       counts,
			Total:        counts.For + counts.Against + counts.Abstain,
			Shares:       shares,
			TotalShare:   totalShare,
			Passed:       passed,
			CanStillPass: canStillPass,
			Verdict:      QuestionVerdict(passed, canStillPass, decided),
		})
	}
	return results
}
