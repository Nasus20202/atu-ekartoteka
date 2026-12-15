package voting

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testQuestionPassed   = "passed"
	testQuestionOpen     = "open"
	testQuestionRejected = "rejected"
)

func TestToQuestionResultsCarriesVerdict(t *testing.T) {
	t.Parallel()
	questions := []QuestionDto{
		{ID: testQuestionPassed, Text: "Passes"},
		{ID: testQuestionOpen, Text: "Open"},
		{ID: testQuestionRejected, Text: "Rejected"},
	}
	shares := []ShareRow{
		{QuestionID: testQuestionPassed, Choice: ChoiceFor, Share: 0.6},
		{QuestionID: testQuestionOpen, Choice: ChoiceFor, Share: 0.2},
		{QuestionID: testQuestionOpen, Choice: ChoiceAgainst, Share: 0.1},
		{QuestionID: testQuestionRejected, Choice: ChoiceAgainst, Share: 0.6},
	}

	active := ToQuestionResults(questions, nil, shares, 1.0, false)
	require.Len(t, active, 3, "active results = %+v", active)
	assert.Equal(t, VerdictPassed, active[0].Verdict, "passed while active = %+v", active[0])
	assert.Equal(t, VerdictOpen, active[1].Verdict, "open while active = %+v", active[1])
	assert.Equal(t, VerdictRejected, active[2].Verdict, "rejected while active = %+v", active[2])

	closed := ToQuestionResults(questions, nil, shares, 1.0, true)
	require.Len(t, closed, 3, "closed results = %+v", closed)
	assert.Equal(t, VerdictPassed, closed[0].Verdict, "passed once closed = %+v", closed[0])
	assert.Equal(t, VerdictRejected, closed[1].Verdict, "open question once closed = %+v", closed[1])
	assert.Equal(t, VerdictRejected, closed[2].Verdict, "rejected once closed = %+v", closed[2])
}
