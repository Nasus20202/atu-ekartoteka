package email

const (
	subjectReset      = "Resetowanie hasła"
	tmplPasswordReset = "password-reset"
	pathResetPassword = "/reset-password"
	labelResetButton  = "Zresetuj hasło"
)

type passwordResetBody struct {
	Name   string
	Button button
}

// PasswordResetMessage is the password reset link.
func PasswordResetMessage(token, name string) (Content, error) {
	return compose(subjectReset, "Link do ustawienia nowego hasła (ważny przez 1 godzinę).", subjectReset, tmplPasswordReset, passwordResetBody{
		Name:   name,
		Button: button{URL: AppURL(pathResetPassword + tokenQuery + token), Label: labelResetButton},
	})
}
