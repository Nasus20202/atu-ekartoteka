package email

const (
	subjectAccountApproved = "Twoje konto zostało zatwierdzone"
	tmplAccountApproved    = "account-approved"
)

type accountApprovedBody struct {
	Name   string
	Button button
}

// AccountApprovedMessage tells a tenant that an admin approved the account.
func AccountApprovedMessage(name string) (Content, error) {
	return compose(subjectAccountApproved, "Twoje konto zostało zatwierdzone.", subjectAccountApproved, tmplAccountApproved, accountApprovedBody{
		Name:   name,
		Button: button{URL: AppURL(pathLogin), Label: loginLabel},
	})
}
