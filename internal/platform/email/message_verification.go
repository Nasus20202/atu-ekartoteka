package email

const (
	subjectVerification = "Potwierdź swój adres email"
	tmplVerification    = "verification"
	pathVerifyEmail     = "/verify-email"
	labelVerification   = "Potwierdź adres email"
)

type verificationBody struct {
	Name   string
	Button button
}

// VerificationMessage is the e-mail address confirmation.
func VerificationMessage(token, name string) (Content, error) {
	return compose(subjectVerification, "Potwierdź swój adres e-mail.", subjectVerification, tmplVerification, verificationBody{
		Name:   name,
		Button: button{URL: AppURL(pathVerifyEmail + tokenQuery + token), Label: labelVerification},
	})
}
