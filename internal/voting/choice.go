package voting

// ChoiceLabels are the Polish names of the answers.
var ChoiceLabels = map[Choice]string{
	ChoiceFor:     "Za",
	ChoiceAgainst: "Przeciw",
	ChoiceAbstain: "Wstrzymał(a) się",
}

// Choices lists every answer in display order.
var Choices = []Choice{ChoiceFor, ChoiceAgainst, ChoiceAbstain}

// ShareChoices are the answers whose udziały are summed.
var ShareChoices = Choices

// AcceptedChoices lists the answers a voting accepts.
func AcceptedChoices(allowAbstain bool) []Choice {
	accepted := make([]Choice, 0, len(Choices))
	for _, choice := range Choices {
		if allowAbstain || choice != ChoiceAbstain {
			accepted = append(accepted, choice)
		}
	}
	return accepted
}
