package email

const (
	subjectNewUserAdmin = "Nowa rejestracja użytkownika - wymaga zatwierdzenia"
	titleNewUserAdmin   = "Nowa rejestracja użytkownika"
	tmplNewUserAdmin    = "new-user-admin"
	pathAdminUsers      = "/admin/users"
	labelAdminPanel     = "Otwórz panel administracyjny"
)

type newUserAdminBody struct {
	UserEmail        string
	UserName         string
	RegistrationDate string
	Button           button
}

// NewUserAdminMessage tells an admin about a registration awaiting approval.
func NewUserAdminMessage(userEmail, userName, registrationDate string) (Content, error) {
	return compose(subjectNewUserAdmin, "Nowa rejestracja wymaga zatwierdzenia.", titleNewUserAdmin, tmplNewUserAdmin, newUserAdminBody{
		UserEmail:        userEmail,
		UserName:         userName,
		RegistrationDate: registrationDate,
		Button:           button{URL: AppURL(pathAdminUsers), Label: labelAdminPanel},
	})
}
