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

func strPtr(value string) *string { return &value }

func validInput() InputRequest {
	return InputRequest{
		HoaID:       "hoa-1",
		Title:       "  Remont dachu ",
		Description: strPtr(" Opis "),
		EndsAt:      strPtr("2026-12-31T10:00:00.000Z"),
		Questions: []QuestionInput{
			{Text: " Czy zgadzasz się? "},
			{Text: "Drugie"},
		},
	}
}

func TestValidateInput(t *testing.T) {
	t.Parallel()
	result := ValidateInput(validInput())
	require.False(t, result.Failed)
	value := result.Value
	assert.Equal(t, "hoa-1", value.HoaID, "got %+v", value)
	assert.Equal(t, "Remont dachu", value.Title, "got %+v", value)
	assert.Equal(t, "Opis", *value.Description, "got %+v", value)
	assert.True(t, value.EndsAt.Equal(time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)), "got %+v", value)
	assert.True(t, value.AllowAbstain, "got %+v", value)
	assert.Len(t, value.Questions, 2, "got %+v", value)
	assert.Equal(t, "Czy zgadzasz się?", value.Questions[0].Text, "got %+v", value)
	assert.Equal(t, "Drugie", value.Questions[1].Text, "got %+v", value)

	empty := validInput()
	empty.Description = strPtr(" ")
	empty.EndsAt = strPtr("")
	parsed := ValidateInput(empty)
	assert.False(t, parsed.Failed, "empty description and deadline: %+v", parsed)
	assert.Nil(t, parsed.Value.Description, "empty description and deadline: %+v", parsed)
	assert.Nil(t, parsed.Value.EndsAt, "empty description and deadline: %+v", parsed)

	cases := []struct {
		name    string
		mutate  func(*InputRequest)
		message string
	}{
		{"no association", func(r *InputRequest) { r.HoaID = "" }, "Choose an HOA"},
		{"blank title", func(r *InputRequest) { r.Title = "  " }, "Enter the voting title"},
		{"nbsp title", func(r *InputRequest) { r.Title = "\u00a0\u00a0" }, "Enter the voting title"},
		{"long title", func(r *InputRequest) { r.Title = strings.Repeat("x", 201) }, "Title can have at most 200 characters"},
		{"title over 200 runes", func(r *InputRequest) { r.Title = strings.Repeat("😀", 201) }, "Title can have at most 200 characters"},
		{"bad deadline", func(r *InputRequest) { r.EndsAt = strPtr("jutro") }, "Invalid voting deadline"},
		{"no questions", func(r *InputRequest) { r.Questions = nil }, "Add at least one question"},
		{"blank question", func(r *InputRequest) { r.Questions = []QuestionInput{{Text: " "}} }, "Question text cannot be empty"},
		{"too many questions", func(r *InputRequest) { r.Questions = manyQuestions(21) }, "A voting can have at most 20 questions"},
		{"long description", func(r *InputRequest) { r.Description = strPtr(strings.Repeat("x", 5001)) }, "Description can have at most 5000 characters"},
		{"long question", func(r *InputRequest) { r.Questions = []QuestionInput{{Text: strings.Repeat("x", 1001)}} }, "A question can have at most 1000 characters"},
		{"title checked before deadline", func(r *InputRequest) { r.Title = ""; r.EndsAt = strPtr("jutro") }, "Enter the voting title"},
		{"deadline checked before questions", func(r *InputRequest) { r.EndsAt = strPtr("jutro"); r.Questions = nil }, "Invalid voting deadline"},
	}
	for _, c := range cases {
		request := validInput()
		c.mutate(&request)
		got := ValidateInput(request)
		assert.True(t, got.Failed, "%s: %+v", c.name, got)
		assert.Equal(t, c.message, got.Message, "%s: %+v", c.name, got)
	}
	twenty := validInput()
	twenty.Questions = manyQuestions(20)
	assert.False(t, ValidateInput(twenty).Failed, "twenty questions are allowed")
}

func manyQuestions(count int) []QuestionInput {
	questions := make([]QuestionInput, count)
	for index := range questions {
		questions[index] = QuestionInput{Text: "a"}
	}
	return questions
}

func TestAbstainBlockedOnlyOnRequest(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		value *bool
		want  bool
	}{{nil, true}} {
		request := validInput()
		request.AllowAbstain = c.value
		parsed := ValidateInput(request)
		assert.False(t, parsed.Failed, "allowAbstain %v: %+v", c.value, parsed)
		assert.Equal(t, c.want, parsed.Value.AllowAbstain, "allowAbstain %v: %+v", c.value, parsed)
	}
	allowed, blocked := true, false
	for _, c := range []struct {
		value *bool
		want  bool
	}{{&allowed, true}, {&blocked, false}} {
		request := validInput()
		request.AllowAbstain = c.value
		parsed := ValidateInput(request)
		assert.False(t, parsed.Failed, "allowAbstain %v: %+v", *c.value, parsed)
		assert.Equal(t, c.want, parsed.Value.AllowAbstain, "allowAbstain %v: %+v", *c.value, parsed)
	}
}

func TestValidateAnswers(t *testing.T) {
	t.Parallel()
	ids := []string{"q1", "q2"}
	good := ValidateAnswers(Answers{"q1": ChoiceFor, "q2": ChoiceAbstain}, ids, AcceptedChoices(true))
	assert.False(t, good.Failed, "got %+v", good)
	assert.Equal(t, ChoiceFor, good.Value["q1"], "got %+v", good)
	assert.Equal(t, ChoiceAbstain, good.Value["q2"], "got %+v", good)
	assert.Len(t, good.Value, 2, "got %+v", good)
	for _, input := range []Answers{
		{"q1": ChoiceFor},
		{"q1": ChoiceFor, "q2": "MAYBE"},
		{"q1": ChoiceFor, "q2": ChoiceAgainst, "q3": ChoiceFor},
		{"q1": ChoiceFor, "other": ChoiceFor},
		{"q1": ChoiceFor, "q2": "for"},
		{},
		nil,
	} {
		got := ValidateAnswers(input, ids, AcceptedChoices(true))
		assert.True(t, got.Failed, "%v: %+v", input, got)
		assert.Equal(t, MsgAnswerAll, got.Message, "%v: %+v", input, got)
	}
	blocked := ValidateAnswers(Answers{"q1": ChoiceFor, "q2": ChoiceAbstain}, ids, AcceptedChoices(false))
	assert.True(t, blocked.Failed, "abstaining is blocked")
	assert.Equal(t, MsgAnswerAll, blocked.Message, "abstaining is blocked")
	assert.False(t, ValidateAnswers(Answers{"q1": ChoiceFor, "q2": ChoiceAgainst}, ids, AcceptedChoices(false)).Failed, "for and against are accepted")
	assert.False(t, ValidateAnswers(Answers{}, nil, AcceptedChoices(true)).Failed, "no questions, no answers")
}

func TestValidateBallotAnswers(t *testing.T) {
	t.Parallel()
	ids, questions := []string{"a1", "a2"}, []string{"q1"}
	choices := AcceptedChoices(true)
	good := ValidateBallotAnswers(BallotAnswers{"a2": {"q1": ChoiceFor}}, ids, questions, choices)
	assert.False(t, good.Failed, "got %+v", good)
	assert.Equal(t, ChoiceFor, good.Value["a2"]["q1"], "got %+v", good)
	assert.Len(t, good.Value, 1, "got %+v", good)
	cases := []struct {
		name    string
		ballots BallotAnswers
		message string
	}{
		{"no ballots", BallotAnswers{}, MsgAnswerOneApartment},
		{"nil ballots", nil, MsgAnswerOneApartment},
		{"unknown apartment", BallotAnswers{"a3": {"q1": ChoiceFor}}, MsgApartmentNotAllowed},
		{"known good then unknown", BallotAnswers{"a1": {"q1": ChoiceFor}, "a3": {"q1": "X"}}, MsgApartmentNotAllowed},
		{"known bad then unknown", BallotAnswers{"a1": {"q1": "X"}, "a3": {"q1": ChoiceFor}}, MsgAnswerAll},
		{"empty answers", BallotAnswers{"a1": {}}, MsgAnswerAll},
		{"toString is not an apartment", BallotAnswers{"toString": {"q1": ChoiceFor}}, MsgApartmentNotAllowed},
	}
	for _, c := range cases {
		got := ValidateBallotAnswers(c.ballots, ids, questions, choices)
		assert.True(t, got.Failed, "%s: %+v", c.name, got)
		assert.Equal(t, c.message, got.Message, "%s: %+v", c.name, got)
	}
	// A known apartment with bad answers is refused before an unknown one.
	keys := []string{"0"}
	order := ValidateBallotAnswers(BallotAnswers{"zzz": {"q1": ChoiceFor}, "0": {"q1": "X"}}, keys, questions, choices)
	assert.True(t, order.Failed, "known apartment checked first: %+v", order)
	assert.Equal(t, MsgAnswerAll, order.Message, "known apartment checked first: %+v", order)
}
