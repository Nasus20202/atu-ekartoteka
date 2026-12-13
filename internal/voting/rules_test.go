package voting

import (
	"encoding/json"
	"math"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	t.Parallel()
	token, err := GenerateConfirmationToken()
	require.NoError(t, err)
	assert.Len(t, token, 43, "generated %q", token)
	assert.True(t, IsConfirmationTokenFormat(token), "generated %q", token)

	seen := map[string]bool{}
	for range 100 {
		next, _ := GenerateConfirmationToken()
		seen[next] = true
	}
	assert.Len(t, seen, 100, "tokens repeat: %d distinct", len(seen))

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
		got := IsConfirmationTokenFormat(value)
		assert.Equal(t, want, got, "IsConfirmationTokenFormat(%q) = %v", value, got)
	}

	hash := HashConfirmationToken(token)
	other, _ := GenerateConfirmationToken()
	assert.Equal(t, HashConfirmationToken(token), hash, "hash %q", hash)
	assert.Len(t, hash, 64, "hash %q", hash)
	assert.NotContains(t, hash, token, "hash %q", hash)
	assert.NotEqual(t, hash, HashConfirmationToken(other), "hash %q", hash)
	got := HashConfirmationToken("abc")
	assert.Equal(t, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", got, "sha256 of abc = %s", got)
}

func TestConfirmationWindows(t *testing.T) {
	t.Parallel()
	now := at("2026-06-01T12:00:00Z")
	got := ConfirmationExpiry(now)
	assert.True(t, got.Equal(at("2026-06-01T12:15:00Z")), "expiry %v", got)
	got = RateLimitWindowStart(at("2026-06-01T12:05:00Z"))
	assert.True(t, got.Equal(now), "window start %v", got)
	cases := map[string]int{
		"12:00:00": 5, "12:01:30": 4, "12:04:59": 1, "12:05:00": 0, "13:00:00": 0, "11:59:00": 5 + 1,
	}
	for clock, want := range cases {
		got := MinutesUntilNextLink(now, at("2026-06-01T"+clock+"Z"))
		assert.Equal(t, want, got, "at %s: %d, want %d", clock, got, want)
	}
}

func TestChangesBallotContent(t *testing.T) {
	t.Parallel()
	current := LockedContent{HoaID: "h1", AllowAbstain: true, Questions: []QuestionInput{{"A"}}}
	input := Input{HoaID: "h1", AllowAbstain: true, Questions: []QuestionInput{{"A"}}, Title: "T"}

	other := input
	other.Title, other.Description, other.EndsAt = "Inny", ptr("Opis"), ptr(time.Now())
	assert.False(t, ChangesBallotContent(current, other), "title, description and deadline may change")
	cases := map[string]func(Input) Input{
		"the association":         func(i Input) Input { i.HoaID = "h2"; return i },
		"abstaining":              func(i Input) Input { i.AllowAbstain = false; return i },
		"a question":              func(i Input) Input { i.Questions = []QuestionInput{{"B"}}; return i },
		"the number of questions": func(i Input) Input { i.Questions = []QuestionInput{{"A"}, {"B"}}; return i },
	}
	for name, change := range cases {
		assert.True(t, ChangesBallotContent(current, change(input)), "does not see a change of %s", name)
	}
}

func TestPercents(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ count, total, want int }{{1, 3, 33}, {2, 3, 67}, {4, 4, 100}, {0, 0, 0}, {1, 2, 50}, {1, 8, 13}} {
		got := ChoicePercent(c.count, c.total)
		assert.Equal(t, c.want, got, "ChoicePercent(%d, %d) = %d", c.count, c.total, got)
	}
	for _, c := range []struct{ share, total, want float64 }{{1, 3, 33.33}, {0.0123, 1, 1.23}, {0.2, 0, 0}, {0.2, -1, 0}, {0.005, 1, 0.5}, {2, 3, 66.67}} {
		got := SharePercent(c.share, c.total)
		assert.InDelta(t, c.want, got, 1e-9, "SharePercent(%v, %v) = %v, want %v", c.share, c.total, got, c.want)
	}
}

func TestIsMajority(t *testing.T) {
	t.Parallel()
	cases := []struct {
		share, total float64
		want         bool
	}{
		{0.5001, 1, true}, {0.5, 1, false}, {0.49, 1, false},
		{0.1 + 0.2 + 0.2, 1, false}, {0, 0, false},
	}
	for _, c := range cases {
		got := IsMajority(c.share, c.total)
		assert.Equal(t, c.want, got, "IsMajority(%v, %v) = %v", c.share, c.total, got)
	}
}

func TestFormatting(t *testing.T) {
	t.Parallel()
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
		assert.Equal(t, want, got, "got %q, want %q", got, want)
	}
}

func TestSharesAddUpAndCanStillPass(t *testing.T) {
	t.Parallel()
	for share, want := range map[float64]bool{1: true, 0.99999: true, 0.98: false, 1.2: false, 0: false} {
		got := SharesAddUp(share)
		assert.Equal(t, want, got, "SharesAddUp(%v) = %v", share, got)
	}
	cases := []struct {
		against, abstain, total float64
		want                    bool
	}{{0.3, 0.1, 1, true}, {0.4, 0.1, 1, false}, {0.6, 0, 1, false}}
	for _, c := range cases {
		got := CanStillPass(c.against, c.abstain, c.total)
		assert.Equal(t, c.want, got, "CanStillPass(%v, %v, %v) = %v", c.against, c.abstain, c.total, got)
	}
}

func TestQuestionVerdict(t *testing.T) {
	t.Parallel()
	for _, decided := range []bool{false, true} {
		assert.Equal(t, VerdictPassed, QuestionVerdict(true, true, decided), "a question with a majority is carried")
	}
	cases := []struct {
		canStillPass, decided bool
		want                  Verdict
	}{
		{true, false, VerdictOpen}, {true, true, VerdictRejected}, {false, false, VerdictRejected},
	}
	for _, c := range cases {
		got := QuestionVerdict(false, c.canStillPass, c.decided)
		assert.Equal(t, c.want, got, "verdict %+v = %s", c, got)
	}
}

func TestStatus(t *testing.T) {
	t.Parallel()
	want := map[Status]string{StatusDraft: "Wersja robocza", StatusActive: "Aktywne", StatusClosed: "Zakończone", StatusArchived: "Zarchiwizowane"}
	for status, label := range want {
		assert.Equal(t, label, StatusLabels[status], "label of %s", status)
	}
	next := NextStatuses(StatusDraft)
	assert.Len(t, next, 1, "next of draft = %v", next)
	assert.Equal(t, StatusActive, next[0], "next of draft = %v", next)
	assert.Empty(t, NextStatuses(StatusArchived), "an archived voting has no next status")
	for _, c := range []struct {
		from, to Status
		want     bool
	}{
		{StatusActive, StatusArchived, true}, {StatusArchived, StatusActive, false},
		{StatusDraft, StatusArchived, false}, {StatusActive, StatusDraft, false},
	} {
		assert.Equal(t, c.want, CanTransition(c.from, c.to), "CanTransition(%s, %s)", c.from, c.to)
	}
	assert.True(t, IsEditable(StatusDraft), "only drafts are editable")
	assert.False(t, IsEditable(StatusActive), "only drafts are editable")
	for status, visible := range map[Status]bool{StatusActive: true, StatusClosed: true, StatusDraft: false, StatusArchived: false} {
		assert.Equal(t, visible, IsTenantVisible(status), "IsTenantVisible(%s)", status)
	}
	assert.True(t, IsStatus("DRAFT"), "IsStatus")
	assert.False(t, IsStatus("OPEN"), "IsStatus")
	assert.False(t, IsStatus(""), "IsStatus")
	assert.False(t, IsStatus("draft"), "IsStatus")
}

func TestIsOpen(t *testing.T) {
	t.Parallel()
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
		got := IsOpen(c.status, c.endsAt, now)
		assert.Equal(t, c.want, got, "IsOpen(%s, %v) = %v", c.status, c.endsAt, got)
	}
}

func TestWording(t *testing.T) {
	t.Parallel()
	for count, want := range map[int]string{
		1: "1 głosowanie czeka na Twój głos", 3: "3 głosowania czekają na Twój głos",
		5: "5 głosowań czeka na Twój głos", 22: "22 głosowania czekają na Twój głos",
	} {
		got := AwaitingVotesSentence(count)
		assert.Equal(t, want, got, "AwaitingVotesSentence(%d) = %q", count, got)
	}
	for count, want := range map[int]string{
		1: "Zapisaliśmy Twój głos dla 1 lokalu.", 2: "Zapisaliśmy Twój głos dla 2 lokali.", 5: "Zapisaliśmy Twój głos dla 5 lokali.",
	} {
		got := SavedVoteSentence(count)
		assert.Equal(t, want, got, "SavedVoteSentence(%d) = %q", count, got)
	}
}

func TestParseListQuery(t *testing.T) {
	t.Parallel()
	got := ParseListQuery(url.Values{})
	assert.Equal(t, AllVotings, got, "without parameters: %+v", got)
	got = ParseListQuery(url.Values{"hoa": {"h1"}, "status": {"ARCHIVED"}, "sort": {"title"}, "order": {"asc"}})
	want := ListQuery{HoaID: ptr("h1"), Status: ptr(StatusArchived), SortKey: SortTitle, Direction: sorting.Asc}
	assert.Equal(t, "h1", *got.HoaID, "got %+v", got)
	assert.Equal(t, StatusArchived, *got.Status, "got %+v", got)
	assert.Equal(t, want.SortKey, got.SortKey, "got %+v", got)
	assert.Equal(t, want.Direction, got.Direction, "got %+v", got)
	for _, params := range []url.Values{
		{"status": {"OPEN"}}, {"sort": {"password"}, "order": {"asc"}}, {"sort": {"toString"}, "order": {"asc"}},
		{"sort": {"title"}, "order": {"up"}}, {"hoa": {"h1", "h2"}},
	} {
		got := ParseListQuery(params)
		assert.Equal(t, AllVotings, got, "%v should be ignored, got %+v", params, got)
	}
}

func decode(t *testing.T, text string) any {
	t.Helper()
	var value any
	err := json.Unmarshal([]byte(text), &value)
	require.NoError(t, err)
	return value
}

func TestEmailBallots(t *testing.T) {
	t.Parallel()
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
	assert.Equal(t, want, string(got), "got %s", got)
	empty, _ := json.Marshal(ToEmailBallots(apartments, questions, BallotAnswers{}))
	assert.Equal(t, "[]", string(empty), "no ballots: %s", empty)
}

func TestFormatNumberAndRoundHalfUpEdges(t *testing.T) {
	t.Parallel()
	got := formatNumber(math.NaN(), 2)
	assert.Equal(t, "NaN", got, "NaN = %q", got)
	got = formatNumber(math.Inf(1), 2)
	assert.Equal(t, "∞", got, "+Inf = %q", got)
	got = formatNumber(math.Inf(-1), 2)
	assert.Equal(t, "-∞", got, "-Inf = %q", got)
	got = formatNumber(1234567.891, 2)
	assert.Equal(t, "1\u00a0234\u00a0567,89", got, "grouped = %q", got)
	got = formatNumber(-42.5, 0)
	assert.False(t, got != "-43" && got != "-42", "negative rounding = %q", got)
	got = formatNumber(0, 2)
	assert.Equal(t, "0", got, "zero = %q", got)
	got2 := roundHalfUp(math.NaN())
	assert.True(t, math.IsNaN(got2), "round NaN = %v", got2)
	got22 := roundHalfUp(math.Inf(1))
	assert.True(t, math.IsInf(got22, 1), "round +Inf = %v", got22)
	got222 := roundHalfUp(2.5)
	assert.InDelta(t, float64(3), got222, 1e-9, "2.5 rounds to %v", got222)
	got2222 := roundHalfUp(2.49)
	assert.InDelta(t, float64(2), got2222, 1e-9, "2.49 rounds to %v", got2222)
	got22222 := roundHalfUp(-1.5)
	assert.InDelta(t, float64(-1), got22222, 1e-9, "-1.5 rounds to %v (halves towards +infinity)", got22222)
}
