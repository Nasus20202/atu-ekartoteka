package email

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testAppURL     = "https://ekartoteka.example.com"
	testPrivacyURL = testAppURL + "/privacy"
)

var tagPattern = regexp.MustCompile(`<[a-zA-Z/!][^>]*>`)

// messageCase is one message with the subject, the key phrases of both parts
// and the one link that the message must carry.
type messageCase struct {
	name    string
	build   func() (Content, error)
	subject string
	phrases []string
	link    string
}

func messageCases() []messageCase {
	ballots := []BallotSummary{
		{Apartment: "Lipowa 1/2", Answers: []Answer{{Question: "Czy remont?", Answer: "Przeciw"}}},
	}
	return []messageCase{
		{
			name:    "verification",
			build:   func() (Content, error) { return VerificationMessage("tok-1", "Anna") },
			subject: "Potwierdź swój adres email",
			phrases: []string{"Witaj Anna!", "Dziękujemy za rejestrację", "Link wygaśnie za 24 godziny."},
			link:    testAppURL + "/verify-email?token=tok-1",
		},
		{
			name:    "passwordReset",
			build:   func() (Content, error) { return PasswordResetMessage("tok-2", "Anna") },
			subject: "Resetowanie hasła",
			phrases: []string{"Witaj Anna,", "Otrzymaliśmy prośbę o zresetowanie hasła", "Link wygaśnie za 1 godzinę."},
			link:    testAppURL + "/reset-password?token=tok-2",
		},
		{
			name:    "accountApproved",
			build:   func() (Content, error) { return AccountApprovedMessage("Anna") },
			subject: "Twoje konto zostało zatwierdzone",
			phrases: []string{"Witaj Anna,", "Administrator zatwierdził Twoje konto", "Dziękujemy za cierpliwość!"},
			link:    testAppURL + "/login",
		},
		{
			name: "accountActivation",
			build: func() (Content, error) {
				return AccountActivationMessage("anna@example.com", "Temp-Pass-1", "Anna")
			},
			subject: "Twoje konto zostało utworzone – ustaw nowe hasło",
			phrases: []string{"Witaj Anna,", "anna@example.com", "Tymczasowe hasło", "Temp-Pass-1", "ustawienie nowego hasła"},
			link:    testAppURL + "/login",
		},
		{
			name: "newUserAdmin",
			build: func() (Content, error) {
				return NewUserAdminMessage("anna@example.com", "Anna Nowak", "2026-01-02 10:00")
			},
			subject: "Nowa rejestracja użytkownika - wymaga zatwierdzenia",
			phrases: []string{"oczekuje na zatwierdzenie", "Anna Nowak", "anna@example.com", "2026-01-02 10:00", "Otwórz panel administracyjny"},
			link:    testAppURL + "/admin/users",
		},
		{
			name: "voteConfirmation",
			build: func() (Content, error) {
				return VoteConfirmationMessage("tok-3", "Remont dachu", ballots, 15, "Anna")
			},
			subject: "Potwierdź swój głos",
			phrases: []string{"Remont dachu", "Lokal Lipowa 1/2", "1. Czy remont? – Przeciw", "Link jest ważny przez 15 minut"},
			link:    testAppURL + "/dashboard/votings/confirm/tok-3",
		},
		{
			name: "votingNotification",
			build: func() (Content, error) {
				return VotingNotificationMessage("v1", "Remont dachu", "Wspólnota Lipowa", "1 grudnia 2026 12:00", "Anna")
			},
			subject: "Nowe głosowanie w Twojej wspólnocie",
			phrases: []string{"Administrator zaprasza do udziału w głosowaniu", "Remont dachu", "Wspólnota Lipowa", "1 grudnia 2026 12:00"},
			link:    testAppURL + "/dashboard/votings/v1",
		},
	}
}

func TestEveryMessageCarriesItsContent(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	for _, tc := range messageCases() {
		t.Run(tc.name, func(t *testing.T) {
			content, err := tc.build()
			require.NoError(t, err)
			assert.Equal(t, tc.subject, content.Subject, "subject = %q, want %q", content.Subject, tc.subject)
			for part, body := range map[string]string{"html": content.HTML, "text": content.Text} {
				for _, phrase := range tc.phrases {
					assert.True(t, strings.Contains(body, phrase), "%s lacks %q", part, phrase)
				}
				assert.True(t, strings.Contains(body, testPrivacyURL), "%s lacks the privacy URL", part)
				assert.NotContains(t, body, "{{", "%s has template syntax left", part)
			}
			assert.True(t, strings.Contains(content.HTML, `href="`+tc.link+`"`), "html lacks the action link %q", tc.link)
			assert.True(t, strings.Contains(content.Text, tc.link), "text lacks the action link %q", tc.link)
			assert.False(t, tagPattern.MatchString(content.Text), "text part contains HTML tags")
			assert.Equal(t, 1, strings.Count(content.Text, testPrivacyURL), "privacy link should appear once per part")
			assert.Equal(t, 1, strings.Count(content.HTML, `href="`+testPrivacyURL+`"`), "privacy link should appear once per part")
			assert.True(t, strings.HasPrefix(content.HTML, "<!DOCTYPE html>"), "html is not a Polish document")
			assert.True(t, strings.Contains(content.HTML, `lang="pl"`), "html is not a Polish document")
		})
	}
}

// Every HTML part comes from the one shared layout: the brand header,
// the privacy footer, a hidden preheader, table-based markup with the
// button styles inlined by the CSS inliner, and the dark-mode rules
// left in the style block.
func TestEveryMessageSharesTheLayout(t *testing.T) {
	t.Setenv(appURLEnv, testAppURL)
	for _, tc := range messageCases() {
		t.Run(tc.name, func(t *testing.T) {
			content, err := tc.build()
			require.NoError(t, err)
			html := content.HTML
			for _, want := range []string{
				`class="preheader"`,
				brand,
				`href="` + testPrivacyURL + `"`,
				`Polityka prywatności`,
				`@media (prefers-color-scheme: dark)`,
				`role="presentation"`,
				`background-color:#2563eb`,
			} {
				assert.True(t, strings.Contains(html, want), "%s: HTML lacks %q", tc.name, want)
			}
			// The stylesheet's own rules are gone from the style block
			// (inlined per element); only the media queries remain.
			assert.NotContains(t, html, `.btn {`, "%s: layout styles were not inlined by the CSS inliner", tc.name)
			assert.NotContains(t, html, `.p {`, "%s: layout styles were not inlined by the CSS inliner", tc.name)
		})
	}
}

func TestVerificationTextPart(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	content, err := VerificationMessage("tok-1", "Anna")
	require.NoError(t, err)
	want := strings.Join([]string{
		"Potwierdź swój adres email",
		"Witaj Anna!",
		"Dziękujemy za rejestrację. Aby dokończyć proces rejestracji, potwierdź swój adres email.",
		"Potwierdź adres email: " + testAppURL + "/verify-email?token=tok-1",
		"Link wygaśnie za 24 godziny.",
		"Jeśli nie rejestrowałeś się w naszym serwisie, zignoruj tę wiadomość.",
		"ATU Ekartoteka\nPolityka prywatności: " + testPrivacyURL,
	}, "\n\n")
	assert.Equal(t, want, content.Text, "text = %q\nwant %q", content.Text, want)
}
