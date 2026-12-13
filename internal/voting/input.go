package voting

import (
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

// InputRequest is a voting as submitted by an admin, before validation.
type InputRequest struct {
	HoaID        string
	Title        string
	Description  *string
	EndsAt       *string
	AllowAbstain *bool
	Questions    []QuestionInput
}

// ValidateInput checks an admin submission and normalizes it into an Input;
// the order of the checks decides the message.
func ValidateInput(request InputRequest) ParseResult[Input] {
	title := strings.TrimSpace(request.Title)
	description := ""
	if request.Description != nil {
		description = strings.TrimSpace(*request.Description)
	}

	if request.HoaID == "" {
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
	endsAt, deadlineMessage := parseDeadline(request.EndsAt)
	if deadlineMessage != "" {
		return fail[Input](deadlineMessage)
	}
	questions, questionErr := validateQuestions(request.Questions)
	if questionErr != "" {
		return fail[Input](questionErr)
	}
	input := Input{
		HoaID:  request.HoaID,
		Title:  title,
		EndsAt: endsAt,
		// Abstaining is blocked only when the admin asks for it.
		AllowAbstain: request.AllowAbstain == nil || *request.AllowAbstain,
		Questions:    questions,
	}
	if description != "" {
		input.Description = &description
	}
	return ok(input)
}

func parseDeadline(raw *string) (*time.Time, string) {
	if raw == nil || *raw == "" {
		return nil, ""
	}
	date, valid := parseDate(*raw)
	if !valid {
		return nil, MsgInvalidDeadline
	}
	return &date, ""
}

func validateQuestions(items []QuestionInput) ([]QuestionInput, string) {
	if len(items) == 0 {
		return nil, MsgNoQuestions
	}
	if len(items) > MaxQuestions {
		return nil, "A voting can have at most " + strconv.Itoa(MaxQuestions) + " questions"
	}
	questions := make([]QuestionInput, 0, len(items))
	for _, item := range items {
		questionText := strings.TrimSpace(item.Text)
		if questionText == "" {
			return nil, MsgEmptyQuestion
		}
		if utf8.RuneCountInString(questionText) > MaxQuestionLength {
			return nil, "A question can have at most " + strconv.Itoa(MaxQuestionLength) + " characters"
		}
		questions = append(questions, QuestionInput{Text: questionText})
	}
	return questions, ""
}

// ValidateAnswers requires exactly one accepted choice for every question of the voting, and nothing else.
func ValidateAnswers(answers Answers, questionIDs []string, choices []Choice) ParseResult[Answers] {
	complete := len(answers) == len(questionIDs)
	validated := Answers{}
	for _, id := range questionIDs {
		choice, present := answers[id]
		if !present || !slices.Contains(choices, choice) {
			complete = false
			break
		}
		validated[id] = choice
	}
	if !complete {
		return fail[Answers](MsgAnswerAll)
	}
	return ok(validated)
}

// ValidateBallotAnswers requires complete answers for at least one of the
// apartments that may vote; the others may vote later. Ballots for apartments
// that may not vote are refused.
func ValidateBallotAnswers(ballots BallotAnswers, apartmentIDs, questionIDs []string, choices []Choice) ParseResult[BallotAnswers] {
	if len(ballots) == 0 {
		return fail[BallotAnswers](MsgAnswerOneApartment)
	}
	validated := BallotAnswers{}
	for _, id := range apartmentIDs {
		answers, present := ballots[id]
		if !present {
			continue
		}
		parsed := ValidateAnswers(answers, questionIDs, choices)
		if parsed.Failed {
			return fail[BallotAnswers](parsed.Message)
		}
		validated[id] = parsed.Value
	}
	for key := range ballots {
		if !slices.Contains(apartmentIDs, key) {
			return fail[BallotAnswers](MsgApartmentNotAllowed)
		}
	}
	return ok(validated)
}
