package email

const (
	subjectAccountActivation = "Twoje konto zostało utworzone – ustaw nowe hasło"
	titleAccountActivation   = "Twoje konto zostało utworzone"
	tmplAccountActivation    = "account-activation"
)

type accountActivationBody struct {
	Name         string
	Email        string
	TempPassword string
	Button       button
}

// AccountActivationMessage carries the login and the temporary password.
func AccountActivationMessage(email, tempPassword, name string) (Content, error) {
	return compose(subjectAccountActivation, "Dane logowania do Twojego konta.", titleAccountActivation, tmplAccountActivation, accountActivationBody{
		Name:         name,
		Email:        email,
		TempPassword: tempPassword,
		Button:       button{URL: AppURL(pathLogin), Label: loginLabel},
	})
}
