package email

import (
	"strings"
	"testing"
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
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(content.HTML, "<script>") {
				t.Error("unescaped script in html")
			}
			if !strings.Contains(content.HTML, "&lt;script&gt;") {
				t.Error("html lacks the escaped value")
			}
			if !strings.Contains(content.Text, evilName) {
				t.Error("text does not keep the value literally")
			}
		})
	}
}

func TestTemplateSyntaxInValuesStaysLiteral(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	const name = "{{.Button.URL}} $& {{end}}"
	content, err := AccountApprovedMessage(name)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content.Text, "Witaj "+name+",") {
		t.Errorf("name altered in text: %q", content.Text)
	}
	if !strings.Contains(content.HTML, "Witaj {{.Button.URL}} $&amp; {{end}},") {
		t.Errorf("name altered in html")
	}
}

func TestOptionalValues(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	withDeadline, _ := VotingNotificationMessage("v1", "Remont dachu", "Wspólnota Lipowa", "1 grudnia 2026 12:00", "Anna")
	withoutDeadline, _ := VotingNotificationMessage("v1", "Remont dachu", "Wspólnota Lipowa", "", "")
	if !strings.Contains(withDeadline.Text, "Termin: 1 grudnia 2026 12:00") || !strings.Contains(withDeadline.HTML, "Termin:") {
		t.Error("deadline missing")
	}
	if strings.Contains(withoutDeadline.Text, "Termin") || strings.Contains(withoutDeadline.HTML, "Termin") {
		t.Error("deadline shown without a deadline")
	}
	anonymous, _ := VerificationMessage("tok", "")
	if !strings.Contains(anonymous.Text, "\n\nWitaj!\n\n") || !strings.Contains(anonymous.HTML, ">Witaj!<") {
		t.Error("greeting without a name")
	}
}

func TestVoteConfirmationNumbersAnswers(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	ballots := []BallotSummary{
		{Apartment: "A", Answers: []Answer{{Question: "Q1", Answer: "Za"}, {Question: "Q2", Answer: "Przeciw"}}},
		{Apartment: "B", Answers: []Answer{{Question: "Q1", Answer: "Wstrzymał się"}}},
	}
	content, _ := VoteConfirmationMessage("tok", "T", ballots, 30, "")
	for _, want := range []string{"Lokal A", "1. Q1 – Za", "2. Q2 – Przeciw", "Lokal B", "1. Q1 – Wstrzymał się"} {
		if !strings.Contains(content.Text, want) || !strings.Contains(content.HTML, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestDetailsAndSubjectsOfActivationAndAdmin(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	activation, _ := AccountActivationMessage("anna@example.com", "Temp-Pass-1", "")
	if !strings.Contains(activation.Text, "Email\nanna@example.com\n\nTymczasowe hasło\nTemp-Pass-1") {
		t.Errorf("stacked details: %q", activation.Text)
	}
	admin, _ := NewUserAdminMessage("a@b.pl", "Anna", "2026-01-02")
	if !strings.Contains(admin.Text, "Imię i nazwisko: Anna\nEmail: a@b.pl\nData rejestracji: 2026-01-02") {
		t.Errorf("inline details: %q", admin.Text)
	}
}
