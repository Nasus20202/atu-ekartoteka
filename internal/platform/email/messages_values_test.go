package email

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const evilName = `<script>alert("x")</script>`

func TestUserValuesAreEscapedInHTMLOnly(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	cases := []struct {
		name  string
		build func() (Content, error)
	}{
		{"verification name", func() (Content, error) { return VerificationMessage("t", evilName) }},
		{"admin user name", func() (Content, error) { return NewUserAdminMessage("a@b.pl", evilName, "date") }},
		{"voting title", func() (Content, error) {
			return VotingNotificationMessage("v", evilName, evilName, evilName, "")
		}},
		{"vote apartment and answer", func() (Content, error) {
			ballots := []BallotSummary{{Apartment: evilName, Answers: []Answer{{Question: evilName, Answer: evilName}}}}
			return VoteConfirmationMessage("t", evilName, ballots, 15, evilName)
		}},
		{"activation password", func() (Content, error) {
			return AccountActivationMessage("a@b.pl", evilName, evilName)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content, err := tc.build()
			require.NoError(t, err)
			assert.NotContains(t, content.HTML, "<script>", "unescaped script in html")
			assert.Contains(t, content.HTML, "&lt;script&gt;", "html lacks the escaped value")
			assert.Contains(t, content.Text, evilName, "text does not keep the value literally")
		})
	}
}

func TestTemplateSyntaxInValuesStaysLiteral(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	const name = "{{.Button.URL}} $& {{end}}"
	content, err := AccountApprovedMessage(name)
	require.NoError(t, err)
	assert.Contains(t, content.Text, "Witaj "+name+",", "name altered in text: %q", content.Text)
	assert.Contains(t, content.HTML, "Witaj {{.Button.URL}} $&amp; {{end}},", "name altered in html")
}

func TestOptionalValues(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	withDeadline, _ := VotingNotificationMessage("v1", "Remont dachu", "Wspólnota Lipowa", "1 grudnia 2026 12:00", "Anna")
	withoutDeadline, _ := VotingNotificationMessage("v1", "Remont dachu", "Wspólnota Lipowa", "", "")
	assert.Contains(t, withDeadline.Text, "Termin: 1 grudnia 2026 12:00", "deadline missing")
	assert.Contains(t, withDeadline.HTML, "Termin:", "deadline missing")
	assert.NotContains(t, withoutDeadline.Text, "Termin", "deadline shown without a deadline")
	assert.NotContains(t, withoutDeadline.HTML, "Termin", "deadline shown without a deadline")
	anonymous, _ := VerificationMessage("tok", "")
	assert.Contains(t, anonymous.Text, "\n\nWitaj!\n\n", "greeting without a name")
	assert.Contains(t, anonymous.HTML, ">Witaj!<", "greeting without a name")
}

func TestVoteConfirmationNumbersAnswers(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	ballots := []BallotSummary{
		{Apartment: "A", Answers: []Answer{{Question: "Q1", Answer: "Za"}, {Question: "Q2", Answer: "Przeciw"}}},
		{Apartment: "B", Answers: []Answer{{Question: "Q1", Answer: "Wstrzymał się"}}},
	}
	content, _ := VoteConfirmationMessage("tok", "T", ballots, 30, "")
	for _, want := range []string{"Lokal A", "1. Q1 – Za", "2. Q2 – Przeciw", "Lokal B", "1. Q1 – Wstrzymał się"} {
		assert.Contains(t, content.Text, want, "missing %q", want)
		assert.Contains(t, content.HTML, want, "missing %q", want)
	}
}

func TestDetailsAndSubjectsOfActivationAndAdmin(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	activation, _ := AccountActivationMessage("anna@example.com", "Temp-Pass-1", "")
	assert.Contains(t, activation.Text, "Email\nanna@example.com\n\nTymczasowe hasło\nTemp-Pass-1", "stacked details: %q", activation.Text)
	admin, _ := NewUserAdminMessage("a@b.pl", "Anna", "2026-01-02")
	assert.Contains(t, admin.Text, "Imię i nazwisko: Anna\nEmail: a@b.pl\nData rejestracji: 2026-01-02", "inline details: %q", admin.Text)
}
