package voting

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Messages of the input checks.
const (
	MsgChooseHOA           = "Choose an HOA"
	MsgTitleRequired       = "Enter the voting title"
	MsgInvalidDeadline     = "Invalid voting deadline"
	MsgNoQuestions         = "Add at least one question"
	MsgEmptyQuestion       = "Question text cannot be empty"
	MsgAnswerAll           = "Answer all questions"
	MsgAnswerOneApartment  = "Answer all questions for at least one apartment"
	MsgApartmentNotAllowed = "You cannot vote for the selected apartment. Refresh the page and try again"
)

// ParseResult is a parsed value or the Polish message of the failed check.
type ParseResult[T any] struct {
	Value   T
	Message string
	Failed  bool
}

func ok[T any](value T) ParseResult[T] { return ParseResult[T]{Value: value} }

func fail[T any](message string) ParseResult[T] {
	return ParseResult[T]{Message: message, Failed: true}
}

// asObject is the old asObject on a decoded JSON value: an array is an object keyed by
// its indexes, any other value that is not an object is empty.
func asObject(raw any) map[string]any {
	switch value := raw.(type) {
	case map[string]any:
		return value
	case []any:
		object := make(map[string]any, len(value))
		for index, item := range value {
			object[strconv.Itoa(index)] = item
		}
		return object
	}
	return map[string]any{}
}

func text(value any) string {
	if str, isString := value.(string); isString {
		return str
	}
	return ""
}

func parseDeadline(raw any) ParseResult[*time.Time] {
	if raw == nil || raw == "" {
		return ok[*time.Time](nil)
	}
	str, isString := raw.(string)
	if !isString {
		return fail[*time.Time](MsgInvalidDeadline)
	}
	date, valid := parseDate(str)
	if !valid {
		return fail[*time.Time](MsgInvalidDeadline)
	}
	return ok(&date)
}

func parseQuestions(raw any) ParseResult[[]QuestionInput] {
	items, isArray := raw.([]any)
	if !isArray || len(items) == 0 {
		return fail[[]QuestionInput](MsgNoQuestions)
	}
	if len(items) > MaxQuestions {
		return fail[[]QuestionInput]("A voting can have at most " + strconv.Itoa(MaxQuestions) + " questions")
	}
	questions := make([]QuestionInput, 0, len(items))
	for _, item := range items {
		questionText := strings.TrimSpace(text(asObject(item)["text"]))
		if questionText == "" {
			return fail[[]QuestionInput](MsgEmptyQuestion)
		}
		if utf8.RuneCountInString(questionText) > MaxQuestionLength {
			return fail[[]QuestionInput]("A question can have at most " + strconv.Itoa(MaxQuestionLength) + " characters")
		}
		questions = append(questions, QuestionInput{Text: questionText})
	}
	return ok(questions)
}

// ParseInput validates a voting as the browser sent it (a decoded JSON value);
// the order of the checks decides the message.
func ParseInput(raw any) ParseResult[Input] {
	fields := asObject(raw)
	title := strings.TrimSpace(text(fields["title"]))
	description := strings.TrimSpace(text(fields["description"]))
	hoaID, isString := fields["hoaId"].(string)

	if !isString || hoaID == "" {
		return fail[Input](MsgChooseHOA)
	}
	if title == "" {
		return fail[Input](MsgTitleRequired)
	}
	if utf8.RuneCountInString(title) > MaxTitleLength {
		return fail[Input]("Title can have at most " + strconv.Itoa(MaxTitleLength) + " characters")
	}
	if utf8.RuneCountInString(description) > MaxDescriptionLen {
		return fail[Input]("Description can have at most " + strconv.Itoa(MaxDescriptionLen) + " characters")
	}
	endsAt := parseDeadline(fields["endsAt"])
	if endsAt.Failed {
		return fail[Input](endsAt.Message)
	}
	questions := parseQuestions(fields["questions"])
	if questions.Failed {
		return fail[Input](questions.Message)
	}
	input := Input{
		HoaID:  hoaID,
		Title:  title,
		EndsAt: endsAt.Value,
		// Abstaining is blocked only when the admin asks for it.
		AllowAbstain: fields["allowAbstain"] != false,
		Questions:    questions.Value,
	}
	if description != "" {
		input.Description = &description
	}
	return ok(input)
}

// ParseAnswers requires exactly one accepted choice for every question of the voting, and nothing else.
func ParseAnswers(raw any, questionIDs []string, choices []Choice) ParseResult[Answers] {
	fields := asObject(raw)
	complete := len(fields) == len(questionIDs)
	answers := Answers{}
	for _, id := range questionIDs {
		choice, isString := fields[id].(string)
		if !isString || !slices.Contains(choices, Choice(choice)) {
			complete = false
			break
		}
		answers[id] = Choice(choice)
	}
	if !complete {
		return fail[Answers](MsgAnswerAll)
	}
	return ok(answers)
}

// ParseBallotAnswers requires complete answers for at least one of the apartments that may vote;
// the others may vote later. raw is the JSON of the object, so the order of the entries
// (which decides the message) is the one Object.entries gives.
func ParseBallotAnswers(raw json.RawMessage, apartmentIDs, questionIDs []string, choices []Choice) ParseResult[BallotAnswers] {
	entries := objectEntries(raw)
	if len(entries) == 0 {
		return fail[BallotAnswers](MsgAnswerOneApartment)
	}
	ballots := BallotAnswers{}
	for _, entry := range entries {
		if !slices.Contains(apartmentIDs, entry.key) {
			return fail[BallotAnswers](MsgApartmentNotAllowed)
		}
		answers := ParseAnswers(entry.value, questionIDs, choices)
		if answers.Failed {
			return fail[BallotAnswers](answers.Message)
		}
		ballots[entry.key] = answers.Value
	}
	return ok(ballots)
}
