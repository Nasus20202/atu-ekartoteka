package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/store"

	"github.com/stretchr/testify/assert"
)

func TestCastBallotsRemainingOutcomes(t *testing.T) {
	t.Parallel()
	sd := newSeed(t)
	ctx := context.Background()
	sd.voting("v", "ACTIVE", nil)
	sd.question("v", "q1")
	sd.apartment("a1", nil)
	answers := voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}}

	// A voting that does not exist reads as closed.
	_, outcome, err := sd.s.CastBallots(ctx, "conf", "missing", "h", "u", answers, now)
	assert.NoError(t, err, "missing voting cast = %q %v, want closed", outcome, err)
	assert.Equal(t, store.CastClosed, outcome, "missing voting cast = %q %v, want closed", outcome, err)

	// An active voting past its deadline is closed, confirmation kept.
	past := now.Add(-time.Hour)
	sd.voting("late", "ACTIVE", &past)
	sd.question("late", "q9")
	lateAnswers := voting.BallotAnswers{"a1": {"q9": voting.ChoiceFor}}
	lateID, err := sd.s.SaveConfirmation(ctx, "late", "u", "hash-late", lateAnswers, now.Add(15*time.Minute))
	require.NoError(t, err)
	_, outcome, err = sd.s.CastBallots(ctx, lateID, "late", "h", "u", lateAnswers, now)
	assert.NoError(t, err, "deadline cast = %q %v, want closed", outcome, err)
	assert.Equal(t, store.CastClosed, outcome, "deadline cast = %q %v, want closed", outcome, err)
	pending, _ := sd.s.FindConfirmationByTokenHash(ctx, "hash-late")
	assert.NotNil(t, pending, "deadline cast must not consume the confirmation")

	// An answer for an unknown question fails the whole cast.
	badAnswers := voting.BallotAnswers{"a1": {"q-unknown": voting.ChoiceFor}}
	badID, err := sd.s.SaveConfirmation(ctx, "v", "u", "hash-bad", badAnswers, now.Add(15*time.Minute))
	require.NoError(t, err)
	count, outcome, err := sd.s.CastBallots(ctx, badID, "v", "h", "u", badAnswers, now)
	assert.NotNil(t, err, "bad question cast = %d %q %v, want an error", count, outcome, err)
	assert.Equal(t, 0, count, "bad question cast = %d %q %v, want an error", count, outcome, err)
	assert.EqualValues(t, "", outcome, "bad question cast = %d %q %v, want an error", count, outcome, err)
}

func TestCreateVotingAndUpdateNotDraft(t *testing.T) {
	t.Parallel()
	sd := newSeed(t)
	ctx := context.Background()
	input := voting.Input{
		HoaID: "h", Title: "Budżet",
		Questions: []voting.QuestionInput{{Text: "Czy budżet?"}, {Text: "Kiedy?"}},
	}
	id, err := sd.s.CreateVoting(ctx, input, now)
	require.NoError(t, err, "create = %q %v", id, err)
	require.NotEqual(t, "", id, "create = %q %v", id, err)
	found, err := sd.s.FindVotingByID(ctx, id)
	require.NoError(t, err, "created = %+v err = %v", found, err)
	require.NotNil(t, found, "created = %+v err = %v", found, err)
	require.Equal(t, 2, len(found.Source.Questions), "created = %+v err = %v", found, err)

	// An unknown HOA violates the foreign key.
	bad := input
	bad.HoaID = "missing-hoa"
	_, err = sd.s.CreateVoting(ctx, bad, now)
	assert.NotNil(t, err, "create with unknown HOA must fail")

	// Updating a missing or non-draft voting reports not-draft.
	sd.voting("live", "ACTIVE", nil)
	sd.question("live", "q1")
	for _, target := range []string{id, "live", "missing"} {
		if target == id {
			// The created voting is a draft: move it live first.
			_, err := sd.s.ChangeVotingStatus(ctx, id, voting.StatusDraft, voting.StatusActive, now)
			require.NoError(t, err)
		}
		outcome, err := sd.s.UpdateDraftVoting(ctx, target, input, now)
		assert.NoError(t, err, "update %s = %q %v, want not-draft", target, outcome, err)
		assert.Equal(t, store.UpdateNotDraft, outcome, "update %s = %q %v, want not-draft", target, outcome, err)
	}
}

func TestListEligibleRecipientsFilters(t *testing.T) {
	t.Parallel()
	sd := newSeed(t)
	ctx := context.Background()
	sd.exec(`INSERT INTO "User" (id, email, status, "updatedAt") VALUES ('outsider', 'o@example.com', 'APPROVED', now())`)
	sd.apartment("a1", nil)

	recipients, err := sd.s.ListEligibleRecipients(ctx, "h", []string{"u", "outsider", "ghost"})
	require.NoError(t, err)
	assert.Equal(t, 1, len(recipients), "recipients = %+v, want only the HOA owner", recipients)
	assert.Equal(t, "u", recipients[0].ID, "recipients = %+v, want only the HOA owner", recipients)
	recipients, err = sd.s.ListEligibleRecipients(ctx, "h", nil)
	assert.NoError(t, err, "empty ids = %+v %v", recipients, err)
	assert.Equal(t, 0, len(recipients), "empty ids = %+v %v", recipients, err)
	recipients, err = sd.s.ListEligibleRecipients(ctx, "elsewhere", []string{"u"})
	assert.NoError(t, err, "foreign hoa = %+v %v", recipients, err)
	assert.Equal(t, 0, len(recipients), "foreign hoa = %+v %v", recipients, err)
}

func TestBallotStoreCancelledAndUnknownQuestion(t *testing.T) {
	t.Parallel()
	sd := newSeed(t)
	ctx := context.Background()
	sd.voting("v", "ACTIVE", nil)
	sd.question("v", "q1")
	sd.apartment("a1", nil)
	answers := voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, _, err := sd.s.CastBallots(cancelled, "c1", "v", "h", "u", answers, now)
	assert.NotNil(t, err, "cancelled cast must fail")
	_, _, err = sd.s.AddMeetingBallot(cancelled, "v", "h", "a1", voting.Answers{"q1": voting.ChoiceFor}, now, now)
	assert.NotNil(t, err, "cancelled meeting ballot must fail")

}
