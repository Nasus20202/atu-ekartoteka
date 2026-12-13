package voting

import (
	"encoding/json"
	"math"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/sorting"
)

func at(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func ptr[T any](value T) *T { return &value }

func TestConfirmationToken(t *testing.T) {
	token, err := GenerateConfirmationToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 43 || !IsConfirmationTokenFormat(token) {
		t.Errorf("generated %q", token)
	}

	seen := map[string]bool{}
	for range 100 {
		next, _ := GenerateConfirmationToken()
		seen[next] = true
	}
	if len(seen) != 100 {
		t.Errorf("tokens repeat: %d distinct", len(seen))
	}

	for value, want := range map[string]bool{
		strings.Repeat("a", 43):        true,
		strings.Repeat("a", 42):        false,
		strings.Repeat("a", 44):        false,
		strings.Repeat("a", 42) + "/":  false,
		strings.Repeat("a", 42) + " ":  false,
		strings.Repeat("a", 42) + "\n": false,
		strings.Repeat("ą", 21) + "a":  false,
		strings.Repeat("a", 42) + "_":  true,
		strings.Repeat("A", 41) + "-_": true,
		"":                             false,
	} {
		if got := IsConfirmationTokenFormat(value); got != want {
			t.Errorf("IsConfirmationTokenFormat(%q) = %v", value, got)
		}
	}

	hash := HashConfirmationToken(token)
	other, _ := GenerateConfirmationToken()
	if hash != HashConfirmationToken(token) || len(hash) != 64 || strings.Contains(hash, token) ||
		HashConfirmationToken(other) == hash {
		t.Errorf("hash %q", hash)
	}
	if got := HashConfirmationToken("abc"); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("sha256 of abc = %s", got)
	}
}

func TestConfirmationWindows(t *testing.T) {
	now := at("2026-06-01T12:00:00Z")
	if got := ConfirmationExpiry(now); !got.Equal(at("2026-06-01T12:15:00Z")) {
		t.Errorf("expiry %v", got)
	}
	if got := RateLimitWindowStart(at("2026-06-01T12:05:00Z")); !got.Equal(now) {
		t.Errorf("window start %v", got)
	}
	cases := map[string]int{
		"12:00:00": 5, "12:01:30": 4, "12:04:59": 1, "12:05:00": 0, "13:00:00": 0, "11:59:00": 5 + 1,
	}
	for clock, want := range cases {
		if got := MinutesUntilNextLink(now, at("2026-06-01T"+clock+"Z")); got != want {
			t.Errorf("at %s: %d, want %d", clock, got, want)
		}
	}
}

func TestChangesBallotContent(t *testing.T) {
	current := LockedContent{HoaID: "h1", AllowAbstain: true, Questions: []QuestionInput{{"A"}}}
	input := Input{HoaID: "h1", AllowAbstain: true, Questions: []QuestionInput{{"A"}}, Title: "T"}

	other := input
	other.Title, other.Description, other.EndsAt = "Inny", ptr("Opis"), ptr(time.Now())
	if ChangesBallotContent(current, other) {
		t.Error("title, description and deadline may change")
	}
	cases := map[string]func(Input) Input{
		"the association":         func(i Input) Input { i.HoaID = "h2"; return i },
		"abstaining":              func(i Input) Input { i.AllowAbstain = false; return i },
		"a question":              func(i Input) Input { i.Questions = []QuestionInput{{"B"}}; return i },
		"the number of questions": func(i Input) Input { i.Questions = []QuestionInput{{"A"}, {"B"}}; return i },
	}
	for name, change := range cases {
		if !ChangesBallotContent(current, change(input)) {
			t.Errorf("does not see a change of %s", name)
		}
	}
}

func TestPercents(t *testing.T) {
	for _, c := range []struct{ count, total, want int }{{1, 3, 33}, {2, 3, 67}, {4, 4, 100}, {0, 0, 0}, {1, 2, 50}, {1, 8, 13}} {
		if got := ChoicePercent(c.count, c.total); got != c.want {
			t.Errorf("ChoicePercent(%d, %d) = %d", c.count, c.total, got)
		}
	}
	for _, c := range []struct{ share, total, want float64 }{{1, 3, 33.33}, {0.0123, 1, 1.23}, {0.2, 0, 0}, {0.2, -1, 0}, {0.005, 1, 0.5}, {2, 3, 66.67}} {
		if got := SharePercent(c.share, c.total); got != c.want {
			t.Errorf("SharePercent(%v, %v) = %v, want %v", c.share, c.total, got, c.want)
		}
	}
}

func TestIsMajority(t *testing.T) {
	cases := []struct {
		share, total float64
		want         bool
	}{
		{0.5001, 1, true}, {0.5, 1, false}, {0.49, 1, false},
		{0.1 + 0.2 + 0.2, 1, false}, {0, 0, false},
	}
	for _, c := range cases {
		if got := IsMajority(c.share, c.total); got != c.want {
			t.Errorf("IsMajority(%v, %v) = %v", c.share, c.total, got)
		}
	}
}

func TestFormatting(t *testing.T) {
	zeroAndNil := map[string]string{
		FormatPercent(12.5):                    "12,5%",
		FormatApartmentShare(ptr(0.012345)):    "1,2345%",
		FormatApartmentShare(nil):              "—",
		FormatPercent(1234):                    "1234%",
		FormatPercent(12345.678):               "12\u00a0345,68%",
		FormatPercent(0):                       "0%",
		FormatPercent(1.005):                   "1,01%",
		FormatApartmentShare(ptr(0.00005)):     "0,005%",
		FormatApartmentShare(ptr(1.0)):         "100%",
		FormatApartmentShare(ptr(0.333333333)): "33,3333%",
	}
	for got, want := range zeroAndNil {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestSharesAddUpAndCanStillPass(t *testing.T) {
	for share, want := range map[float64]bool{1: true, 0.99999: true, 0.98: false, 1.2: false, 0: false} {
		if got := SharesAddUp(share); got != want {
			t.Errorf("SharesAddUp(%v) = %v", share, got)
		}
	}
	cases := []struct {
		against, abstain, total float64
		want                    bool
	}{{0.3, 0.1, 1, true}, {0.4, 0.1, 1, false}, {0.6, 0, 1, false}}
	for _, c := range cases {
		if got := CanStillPass(c.against, c.abstain, c.total); got != c.want {
			t.Errorf("CanStillPass(%v, %v, %v) = %v", c.against, c.abstain, c.total, got)
		}
	}
}

func TestQuestionVerdict(t *testing.T) {
	for _, decided := range []bool{false, true} {
		if QuestionVerdict(true, true, decided) != VerdictPassed {
			t.Error("a question with a majority is carried")
		}
	}
	cases := []struct {
		canStillPass, decided bool
		want                  Verdict
	}{
		{true, false, VerdictOpen}, {true, true, VerdictRejected}, {false, false, VerdictRejected},
	}
	for _, c := range cases {
		if got := QuestionVerdict(false, c.canStillPass, c.decided); got != c.want {
			t.Errorf("verdict %+v = %s", c, got)
		}
	}
}

func TestStatus(t *testing.T) {
	want := map[Status]string{StatusDraft: "Wersja robocza", StatusActive: "Aktywne", StatusClosed: "Zakończone", StatusArchived: "Zarchiwizowane"}
	for status, label := range want {
		if StatusLabels[status] != label {
			t.Errorf("label of %s", status)
		}
	}
	if next := NextStatuses(StatusDraft); len(next) != 1 || next[0] != StatusActive {
		t.Errorf("next of draft = %v", next)
	}
	if len(NextStatuses(StatusArchived)) != 0 {
		t.Error("an archived voting has no next status")
	}
	for _, c := range []struct {
		from, to Status
		want     bool
	}{
		{StatusActive, StatusArchived, true}, {StatusArchived, StatusActive, false},
		{StatusDraft, StatusArchived, false}, {StatusActive, StatusDraft, false},
	} {
		if CanTransition(c.from, c.to) != c.want {
			t.Errorf("CanTransition(%s, %s)", c.from, c.to)
		}
	}
	if !IsEditable(StatusDraft) || IsEditable(StatusActive) {
		t.Error("only drafts are editable")
	}
	for status, visible := range map[Status]bool{StatusActive: true, StatusClosed: true, StatusDraft: false, StatusArchived: false} {
		if IsTenantVisible(status) != visible {
			t.Errorf("IsTenantVisible(%s)", status)
		}
	}
	if !IsStatus("DRAFT") || IsStatus("OPEN") || IsStatus("") || IsStatus("draft") {
		t.Error("IsStatus")
	}
}

func TestIsOpen(t *testing.T) {
	now := at("2026-06-01T12:00:00Z")
	cases := []struct {
		status Status
		endsAt *time.Time
		want   bool
	}{
		{StatusActive, nil, true},
		{StatusActive, ptr(at("2026-06-02T00:00:00Z")), true},
		{StatusActive, ptr(now), false},
		{StatusActive, ptr(at("2026-05-01T00:00:00Z")), false},
		{StatusDraft, nil, false},
		{StatusClosed, nil, false},
	}
	for _, c := range cases {
		if got := IsOpen(c.status, c.endsAt, now); got != c.want {
			t.Errorf("IsOpen(%s, %v) = %v", c.status, c.endsAt, got)
		}
	}
}

func TestWording(t *testing.T) {
	for count, want := range map[int]string{
		1: "1 głosowanie czeka na Twój głos", 3: "3 głosowania czekają na Twój głos",
		5: "5 głosowań czeka na Twój głos", 22: "22 głosowania czekają na Twój głos",
	} {
		if got := AwaitingVotesSentence(count); got != want {
			t.Errorf("AwaitingVotesSentence(%d) = %q", count, got)
		}
	}
	for count, want := range map[int]string{
		1: "Zapisaliśmy Twój głos dla 1 lokalu.", 2: "Zapisaliśmy Twój głos dla 2 lokali.", 5: "Zapisaliśmy Twój głos dla 5 lokali.",
	} {
		if got := SavedVoteSentence(count); got != want {
			t.Errorf("SavedVoteSentence(%d) = %q", count, got)
		}
	}
}

func TestParseListQuery(t *testing.T) {
	if got := ParseListQuery(url.Values{}); got != AllVotings {
		t.Errorf("without parameters: %+v", got)
	}
	got := ParseListQuery(url.Values{"hoa": {"h1"}, "status": {"ARCHIVED"}, "sort": {"title"}, "order": {"asc"}})
	want := ListQuery{HoaID: ptr("h1"), Status: ptr(StatusArchived), SortKey: SortTitle, Direction: sorting.Asc}
	if *got.HoaID != "h1" || *got.Status != StatusArchived || got.SortKey != want.SortKey || got.Direction != want.Direction {
		t.Errorf("got %+v", got)
	}
	for _, params := range []url.Values{
		{"status": {"OPEN"}}, {"sort": {"password"}, "order": {"asc"}}, {"sort": {"toString"}, "order": {"asc"}},
		{"sort": {"title"}, "order": {"up"}}, {"hoa": {"h1", "h2"}},
	} {
		if got := ParseListQuery(params); got != AllVotings {
			t.Errorf("%v should be ignored, got %+v", params, got)
		}
	}
}

func decode(t *testing.T, text string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestEmailBallots(t *testing.T) {
	apartments := []BallotApartment{
		{ID: "a1", Apartment: apartment("Lipowa", "1", "2")},
		{ID: "a2", Apartment: apartment("Lipowa", "1", "3")},
		{ID: "a3", Apartment: apartment("Lipowa", "1", "4")},
	}
	questions := []QuestionText{{"q1", "Pierwsze"}, {"q2", "Drugie"}}
	answers := BallotAnswers{
		"a1": {"q1": ChoiceFor, "q2": ChoiceAbstain},
		"a3": {"q1": ChoiceAgainst, "q2": ChoiceFor},
	}
	got, _ := json.Marshal(ToEmailBallots(apartments, questions, answers))
	want := `[{"apartment":"Lipowa 1/2","answers":[{"question":"Pierwsze","answer":"Za"},{"question":"Drugie","answer":"Wstrzymał(a) się"}]},` +
		`{"apartment":"Lipowa 1/4","answers":[{"question":"Pierwsze","answer":"Przeciw"},{"question":"Drugie","answer":"Za"}]}]`
	if string(got) != want {
		t.Errorf("got %s", got)
	}
	empty, _ := json.Marshal(ToEmailBallots(apartments, questions, BallotAnswers{}))
	if string(empty) != "[]" {
		t.Errorf("no ballots: %s", empty)
	}
}

func TestFormatNumberAndRoundHalfUpEdges(t *testing.T) {
	if got := formatNumber(math.NaN(), 2); got != "NaN" {
		t.Errorf("NaN = %q", got)
	}
	if got := formatNumber(math.Inf(1), 2); got != "∞" {
		t.Errorf("+Inf = %q", got)
	}
	if got := formatNumber(math.Inf(-1), 2); got != "-∞" {
		t.Errorf("-Inf = %q", got)
	}
	if got := formatNumber(1234567.891, 2); got != "1\u00a0234\u00a0567,89" {
		t.Errorf("grouped = %q", got)
	}
	if got := formatNumber(-42.5, 0); got != "-43" && got != "-42" {
		t.Errorf("negative rounding = %q", got)
	}
	if got := formatNumber(0, 2); got != "0" {
		t.Errorf("zero = %q", got)
	}
	if got := roundHalfUp(math.NaN()); !math.IsNaN(got) {
		t.Errorf("round NaN = %v", got)
	}
	if got := roundHalfUp(math.Inf(1)); !math.IsInf(got, 1) {
		t.Errorf("round +Inf = %v", got)
	}
	if got := roundHalfUp(2.5); got != 3 {
		t.Errorf("2.5 rounds to %v", got)
	}
	if got := roundHalfUp(2.49); got != 2 {
		t.Errorf("2.49 rounds to %v", got)
	}
	if got := roundHalfUp(-1.5); got != -1 {
		t.Errorf("-1.5 rounds to %v (halves towards +infinity)", got)
	}
}
