package emailpreview

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
)

const (
	dirPermissions  = 0o750
	filePermissions = 0o600
	recipientName   = "Anna Nowak"
	votingTitle     = "Uchwała w sprawie remontu dachu"
	apartmentOne    = "ul. Testowa 11/1"
	apartmentTwo    = "ul. Testowa 11/2"
	question        = "Czy remontujemy dach?"
)

// sample is a message with the arguments of e2e/visual/emails.spec.ts; the
// file name is the name of its screenshot.
type sample struct {
	file    string
	message string
	args    email.PreviewArgs
}

//nolint:gosec // G101 false positive: sample data for a preview, not a credential
var samples = []sample{
	{"verification-email", email.PreviewVerification, email.PreviewArgs{Token: "token", Name: recipientName}},
	{"password-reset", email.PreviewPasswordReset, email.PreviewArgs{Token: "token", Name: recipientName}},
	{"account-approved", email.PreviewAccountApproved, email.PreviewArgs{Name: recipientName}},
	{"account-activation", email.PreviewAccountActivation, email.PreviewArgs{
		Email: "anna.nowak@example.com", TempPassword: "Tymczasowe-Haslo-42", Name: recipientName,
	}},
	{"new-user-registration-admin", email.PreviewNewUserAdmin, email.PreviewArgs{
		UserEmail: "anna.nowak@example.com", UserName: recipientName, RegistrationDate: "2026-01-15 10:30",
	}},
	{"voting-notification", email.PreviewVotingNotification, email.PreviewArgs{
		VotingID: "voting-id", VotingTitle: votingTitle, HoaName: "Wspólnota Testowa",
		EndsAt: "31 stycznia 2026 12:00", Name: recipientName,
	}},
	{"vote-confirmation", email.PreviewVoteConfirmation, email.PreviewArgs{
		Token: "token", VotingTitle: votingTitle, ValidForMinutes: 30, Name: recipientName,
		Ballots: []email.BallotSummary{
			{Apartment: apartmentOne, Answers: []email.Answer{{Question: question, Answer: "Za"}}},
			{Apartment: apartmentTwo, Answers: []email.Answer{{Question: question, Answer: "Przeciw"}}},
		},
	}},
}

// writeAll writes every sample as <name>.html and <name>.txt into dir.
func writeAll(dir string) error {
	if err := os.MkdirAll(dir, dirPermissions); err != nil {
		return fmt.Errorf("email preview: %w", err)
	}
	for _, s := range samples {
		content, err := email.BuildPreview(s.message, s.args)
		if err != nil {
			return fmt.Errorf("email preview: %w", err)
		}
		for ext, body := range map[string]string{".html": content.HTML, ".txt": content.Text} {
			if err := os.WriteFile(filepath.Join(dir, s.file+ext), []byte(body), filePermissions); err != nil {
				return fmt.Errorf("email preview: %w", err)
			}
		}
	}
	return nil
}
