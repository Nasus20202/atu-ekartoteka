package email

const (
	subjectVoteConfirmation = "Potwierdź swój głos"
	tmplVoteConfirmation    = "vote-confirmation"
	pathVoteConfirm         = "/dashboard/votings/confirm/"
	labelVoteButton         = "Potwierdź głos"
)

// BallotSummary is one apartment's answers shown in the vote confirmation.
type BallotSummary struct {
	Apartment string   `json:"apartment"`
	Answers   []Answer `json:"answers"`
}

// Answer is one question with the chosen answer.
type Answer struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type voteConfirmationBody struct {
	Name            string
	VotingTitle     string
	Ballots         []ballotView
	ValidForMinutes int
	Button          button
}

// ballotView is a BallotSummary with its answers numbered for display.
type ballotView struct {
	Apartment string
	Answers   []answerView
}

type answerView struct {
	Number   int
	Question string
	Answer   string
}

// VoteConfirmationMessage carries the link that confirms a cast vote.
func VoteConfirmationMessage(token, votingTitle string, ballots []BallotSummary, validForMinutes int, name string) (Content, error) {
	return compose(subjectVoteConfirmation, "Potwierdź swój głos w głosowaniu.", subjectVoteConfirmation, tmplVoteConfirmation, voteConfirmationBody{
		Name:            name,
		VotingTitle:     votingTitle,
		Ballots:         ballotViews(ballots),
		ValidForMinutes: validForMinutes,
		Button:          button{URL: AppURL(pathVoteConfirm + token), Label: labelVoteButton},
	})
}

func ballotViews(ballots []BallotSummary) []ballotView {
	views := make([]ballotView, 0, len(ballots))
	for _, ballot := range ballots {
		view := ballotView{Apartment: ballot.Apartment, Answers: make([]answerView, 0, len(ballot.Answers))}
		for i, answer := range ballot.Answers {
			view.Answers = append(view.Answers, answerView{Number: i + 1, Question: answer.Question, Answer: answer.Answer})
		}
		views = append(views, view)
	}
	return views
}
