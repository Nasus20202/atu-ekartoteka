package voting

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
)

func apartment(address, building, number string) labels.Apartment {
	return labels.Apartment{Address: &address, Building: &building, Number: number}
}

func validInput() map[string]any {
	return map[string]any{
		"hoaId":       "hoa-1",
		"title":       "  Remont dachu ",
		"description": " Opis ",
		"endsAt":      "2026-12-31T10:00:00.000Z",
		"questions":   []any{map[string]any{"text": " Czy zgadzasz się? "}, map[string]any{"text": "Drugie"}},
	}
}

func with(base map[string]any, key string, value any) map[string]any {
	copied := map[string]any{}
	for k, v := range base {
		copied[k] = v
	}
	if value == missing {
		delete(copied, key)
	} else {
		copied[key] = value
	}
	return copied
}

const missing = "\x00missing"

func TestParseInput(t *testing.T) {
	t.Parallel()
	result := ParseInput(validInput())
	require.False(t, result.Failed)
	value := result.Value
	assert.Equal(t, "hoa-1", value.HoaID, "got %+v", value)
	assert.Equal(t, "Remont dachu", value.Title, "got %+v", value)
	assert.Equal(t, "Opis", *value.Description, "got %+v", value)
	assert.True(t, value.EndsAt.Equal(time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)), "got %+v", value)
	assert.True(t, value.AllowAbstain, "got %+v", value)
	assert.Equal(t, 2, len(value.Questions), "got %+v", value)
	assert.Equal(t, "Czy zgadzasz się?", value.Questions[0].Text, "got %+v", value)
	assert.Equal(t, "Drugie", value.Questions[1].Text, "got %+v", value)

	empty := ParseInput(with(with(validInput(), "description", " "), "endsAt", ""))
	assert.False(t, empty.Failed, "empty description and deadline: %+v", empty)
	assert.Nil(t, empty.Value.Description, "empty description and deadline: %+v", empty)
	assert.Nil(t, empty.Value.EndsAt, "empty description and deadline: %+v", empty)

	cases := []struct {
		name    string
		input   any
		message string
	}{
		{"no association", with(validInput(), "hoaId", missing), "Choose an HOA"},
		{"empty association", with(validInput(), "hoaId", ""), "Choose an HOA"},
		{"blank title", with(validInput(), "title", "  "), "Enter the voting title"},
		{"nbsp title", with(validInput(), "title", "\u00a0\u00a0"), "Enter the voting title"},
		{"long title", with(validInput(), "title", strings.Repeat("x", 201)), "Title can have at most 200 characters"},
		{"title over 200 runes", with(validInput(), "title", strings.Repeat("😀", 201)), "Title can have at most 200 characters"},
		{"bad deadline", with(validInput(), "endsAt", "jutro"), "Invalid voting deadline"},
		{"no questions", with(validInput(), "questions", []any{}), "Add at least one question"},
		{"questions not an array", with(validInput(), "questions", "x"), "Add at least one question"},
		{"blank question", with(validInput(), "questions", []any{map[string]any{"text": " "}}), "Question text cannot be empty"},
		{"too many questions", with(validInput(), "questions", manyQuestions(21)), "A voting can have at most 20 questions"},
		{"null", nil, "Choose an HOA"},
		{"long description", with(validInput(), "description", strings.Repeat("x", 5001)), "Description can have at most 5000 characters"},
		{"long question", with(validInput(), "questions", []any{map[string]any{"text": strings.Repeat("x", 1001)}}), "A question can have at most 1000 characters"},
		{"question not an object", with(validInput(), "questions", []any{"nie obiekt"}), "Question text cannot be empty"},
		{"numeric deadline", with(validInput(), "endsAt", float64(12345)), "Invalid voting deadline"},
		{"boolean deadline", with(validInput(), "endsAt", false), "Invalid voting deadline"},
		{"title checked before deadline", with(with(validInput(), "title", ""), "endsAt", "jutro"), "Enter the voting title"},
		{"deadline checked before questions", with(with(validInput(), "endsAt", "jutro"), "questions", []any{}), "Invalid voting deadline"},
	}
	for _, c := range cases {
		got := ParseInput(c.input)
		assert.True(t, got.Failed, "%s: %+v", c.name, got)
		assert.Equal(t, c.message, got.Message, "%s: %+v", c.name, got)
	}
	got := ParseInput(with(validInput(), "questions", manyQuestions(20)))
	assert.False(t, got.Failed, "twenty questions are allowed")
}

func manyQuestions(count int) []any {
	questions := make([]any, count)
	for index := range questions {
		questions[index] = map[string]any{"text": "a"}
	}
	return questions
}

func TestAbstainBlockedOnlyOnRequest(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		value any
		want  bool
	}{{missing, true}, {true, true}, {"false", true}, {nil, true}, {float64(0), true}, {false, false}} {
		parsed := ParseInput(with(validInput(), "allowAbstain", c.value))
		assert.False(t, parsed.Failed, "allowAbstain %v: %+v", c.value, parsed)
		assert.Equal(t, c.want, parsed.Value.AllowAbstain, "allowAbstain %v: %+v", c.value, parsed)
	}
}

func TestParseAnswers(t *testing.T) {
	t.Parallel()
	ids := []string{"q1", "q2"}
	good := ParseAnswers(decode(t, `{"q1":"FOR","q2":"ABSTAIN"}`), ids, AcceptedChoices(true))
	assert.False(t, good.Failed, "got %+v", good)
	assert.Equal(t, ChoiceFor, good.Value["q1"], "got %+v", good)
	assert.Equal(t, ChoiceAbstain, good.Value["q2"], "got %+v", good)
	assert.Equal(t, 2, len(good.Value), "got %+v", good)
	for _, input := range []string{
		`{"q1":"FOR"}`, `{"q1":"FOR","q2":"MAYBE"}`, `{"q1":"FOR","q2":"AGAINST","q3":"FOR"}`,
		`{"q1":"FOR","other":"FOR"}`, `"FOR"`, `null`, `{"q1":"FOR","q2":1}`, `{"q1":"FOR","q2":null}`,
		`["FOR","FOR"]`, `{"q1":"for","q2":"FOR"}`,
	} {
		got := ParseAnswers(decode(t, input), ids, AcceptedChoices(true))
		assert.True(t, got.Failed, "%s: %+v", input, got)
		assert.Equal(t, MsgAnswerAll, got.Message, "%s: %+v", input, got)
	}
	blocked := ParseAnswers(decode(t, `{"q1":"FOR","q2":"ABSTAIN"}`), ids, AcceptedChoices(false))
	assert.True(t, blocked.Failed, "abstaining is blocked")
	assert.Equal(t, MsgAnswerAll, blocked.Message, "abstaining is blocked")
	assert.False(t, ParseAnswers(decode(t, `{"q1":"FOR","q2":"AGAINST"}`), ids, AcceptedChoices(false)).Failed, "for and against are accepted")
	assert.False(t, ParseAnswers(decode(t, `{}`), nil, AcceptedChoices(true)).Failed, "no questions, no answers")
}

func TestParseBallotAnswers(t *testing.T) {
	t.Parallel()
	ids, questions := []string{"a1", "a2"}, []string{"q1"}
	choices := AcceptedChoices(true)
	good := ParseBallotAnswers([]byte(`{"a2":{"q1":"FOR"}}`), ids, questions, choices)
	assert.False(t, good.Failed, "got %+v", good)
	assert.Equal(t, ChoiceFor, good.Value["a2"]["q1"], "got %+v", good)
	assert.Equal(t, 1, len(good.Value), "got %+v", good)
	cases := map[string]string{
		`{}`: MsgAnswerOneApartment, `null`: MsgAnswerOneApartment, `"x"`: MsgAnswerOneApartment, `[]`: MsgAnswerOneApartment,
		`{"a3":{"q1":"FOR"}}`:                 MsgApartmentNotAllowed,
		`{"a1":{"q1":"FOR"},"a3":{"q1":"X"}}`: MsgApartmentNotAllowed,
		`{"a1":{"q1":"X"},"a3":{"q1":"FOR"}}`: MsgAnswerAll,
		`{"a1":{}}`:                           MsgAnswerAll,
		`{"toString":{"q1":"FOR"}}`:           MsgApartmentNotAllowed,
		`{"a1":{"q1":"FOR"},"a2":"FOR"}`:      MsgAnswerAll,
	}
	for input, message := range cases {
		got := ParseBallotAnswers([]byte(input), ids, questions, choices)
		assert.True(t, got.Failed, "%s: %+v", input, got)
		assert.Equal(t, message, got.Message, "%s: %+v", input, got)
	}
	// Object.entries lists integer-like keys first, so "0" is checked before "zzz".
	order := ParseBallotAnswers([]byte(`{"zzz":{"q1":"FOR"},"0":{"q1":"X"}}`), []string{"0"}, questions, choices)
	assert.True(t, order.Failed, "integer keys first: %+v", order)
	assert.Equal(t, MsgAnswerAll, order.Message, "integer keys first: %+v", order)
	last := ParseBallotAnswers([]byte(`{"a1":{"q1":"X"},"a1":{"q1":"FOR"}}`), ids, questions, choices)
	assert.False(t, last.Failed, "a repeated key keeps its last value: %+v", last)
}
