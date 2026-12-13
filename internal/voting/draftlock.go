package voting

// LockedContent is the part of a stored voting that entered ballots depend on.
type LockedContent struct {
	HoaID        string
	AllowAbstain bool
	Questions    []QuestionInput
}

// ChangesBallotContent reports whether the input changes what the entered ballots answer:
// the association, the accepted answers or the questions.
func ChangesBallotContent(current LockedContent, input Input) bool {
	if current.HoaID != input.HoaID ||
		current.AllowAbstain != input.AllowAbstain ||
		len(current.Questions) != len(input.Questions) {
		return true
	}
	for index, question := range current.Questions {
		if question.Text != input.Questions[index].Text {
			return true
		}
	}
	return false
}
