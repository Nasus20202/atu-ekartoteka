package email

const (
	subjectVotingNotification = "Nowe głosowanie w Twojej wspólnocie"
	tmplVotingNotification    = "voting-notification"
	pathVotingDashboard       = "/dashboard/votings/"
	labelVotingButton         = "Przejdź do głosowania"
)

type votingNotificationBody struct {
	Name        string
	VotingTitle string
	HoaName     string
	EndsAt      string
	Button      button
}

// VotingNotificationMessage invites a tenant to a voting; endsAt may be empty.
func VotingNotificationMessage(votingID, votingTitle, hoaName, endsAt, name string) (Content, error) {
	return compose(subjectVotingNotification, "Nowe głosowanie czeka na Twój głos.", subjectVotingNotification, tmplVotingNotification, votingNotificationBody{
		Name:        name,
		VotingTitle: votingTitle,
		HoaName:     hoaName,
		EndsAt:      endsAt,
		Button:      button{URL: AppURL(pathVotingDashboard + votingID), Label: labelVotingButton},
	})
}
