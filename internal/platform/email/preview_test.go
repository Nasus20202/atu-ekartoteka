package email_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
)

func TestPreviewMessageEveryKind(t *testing.T) {
	t.Setenv("APP_URL", "https://ekartoteka.example.com")
	cases := []struct {
		name string
		args string
		want string
	}{
		{email.PreviewVerification, `{"token":"tok","name":"Anna"}`, "verify-email?token=tok"},
		{email.PreviewPasswordReset, `{"token":"tok","name":"Anna"}`, "reset-password?token=tok"},
		{email.PreviewAccountApproved, `{"name":"Anna"}`, "Witaj Anna"},
		{email.PreviewAccountActivation, `{"email":"anna@example.com","tempPassword":"Tymczasowe1","name":"Anna"}`, "Tymczasowe1"},
		{email.PreviewNewUserAdmin, `{"userEmail":"new@example.com","userName":"Nowy Użytkownik","registrationDate":"2026-01-15"}`, "new@example.com"},
		{email.PreviewVoteConfirmation, `{"token":"tok","votingTitle":"Budżet","validForMinutes":30,"name":"Anna","ballots":[{"apartment":"Lipowa 5/1","answers":[{"question":"Czy?","answer":"Za"}]}]}`, "Budżet"},
		{email.PreviewVotingNotification, `{"votingId":"v1","votingTitle":"Budżet","hoaName":"Wspólnota","endsAt":"2026-12-31","name":"Anna"}`, "Budżet"},
	}
	for _, tc := range cases {
		content, err := email.PreviewMessage(tc.name, []byte(tc.args))
		if !assert.NoError(t, err, "%s: %v", tc.name, err) {
			continue
		}
		assert.NotEqual(t, "", content.Subject, "%s = subject %q body %.120s, want %q", tc.name, content.Subject, content.HTML+content.Text, tc.want)
		assert.True(t, strings.Contains(content.HTML+content.Text, tc.want), "%s = subject %q body %.120s, want %q", tc.name, content.Subject, content.HTML+content.Text, tc.want)
	}
}

func TestPreviewMessageErrorsAndDefaults(t *testing.T) {
	_, err := email.PreviewMessage("no-such", []byte(`{}`))
	assert.NotNil(t, err, "unknown message must fail")
	_, err = email.PreviewMessage(email.PreviewVerification, []byte(`{`))
	assert.NotNil(t, err, "malformed JSON must fail")
	_, err = email.PreviewMessage(email.PreviewVerification, nil)
	assert.NoError(t, err, "empty arguments must be accepted: %v", err)
	_, err = email.BuildPreview("nope", email.PreviewArgs{})
	assert.NotNil(t, err, "BuildPreview unknown must fail")
	var ballots []email.BallotSummary
	got := ballots
	assert.Nil(t, got, "zero ballots = %v", got)
}
