package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

type seed struct {
	s    *store.Votings
	exec func(sql string, args ...any)
}

func newSeed(t *testing.T) seed {
	t.Helper()
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO "User" (id, email, status, "updatedAt") VALUES ('u', 'u@example.com', 'APPROVED', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h', 'h', 'H', now())`)
	return seed{s: store.NewVotings(db), exec: exec}
}

func (sd seed) voting(id, status string, endsAt *time.Time) {
	sd.exec(`INSERT INTO "Voting" (id, "hoaId", title, status, "endsAt", "updatedAt") VALUES ($1, 'h', $1, $2, $3, $4)`,
		id, status, endsAt, now)
}

func (sd seed) question(votingID, id string) {
	sd.exec(`INSERT INTO "VotingQuestion" (id, "votingId", position, text) VALUES ($1, $2, 0, $1)`, id, votingID)
}

func (sd seed) apartment(id string, share *float64) {
	sd.exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "shareNumerator", "shareDenominator", "updatedAt")
		VALUES ($1, '1', 'h', 'u', true, $1, $1, $2, 100, now())`, id, share)
}

func TestCastBallotsSingleUse(t *testing.T) {
	sd := newSeed(t)
	ctx := context.Background()
	sd.voting("v", "ACTIVE", nil)
	sd.question("v", "q1")
	sd.apartment("a1", nil)
	answers := voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}}

	confirmationID, err := sd.s.SaveConfirmation(ctx, "v", "u", "hash1", answers, now.Add(15*time.Minute))
	require.NoError(t, err)
	count, outcome, err := sd.s.CastBallots(ctx, confirmationID, "v", "h", "u", answers, now)
	require.NoError(t, err, "cast = %d %q %v, want 1 ok", count, outcome, err)
	require.Equal(t, 1, count, "cast = %d %q %v, want 1 ok", count, outcome, err)
	require.Equal(t, store.CastOK, outcome, "cast = %d %q %v, want 1 ok", count, outcome, err)
	// The link is single-use: the confirmation row is gone.
	count, outcome, err = sd.s.CastBallots(ctx, confirmationID, "v", "h", "u", answers, now)
	assert.NoError(t, err, "second cast = %d %q %v, want consumed", count, outcome, err)
	assert.Equal(t, 0, count, "second cast = %d %q %v, want consumed", count, outcome, err)
	assert.Equal(t, store.CastConsumed, outcome, "second cast = %d %q %v, want consumed", count, outcome, err)
	// A fresh confirmation for the same apartment has nothing left to vote.
	secondID, err := sd.s.SaveConfirmation(ctx, "v", "u", "hash2", answers, now.Add(15*time.Minute))
	require.NoError(t, err)
	count, outcome, err = sd.s.CastBallots(ctx, secondID, "v", "h", "u", answers, now)
	assert.NoError(t, err, "cast after voting = %d %q %v, want nothing-to-vote", count, outcome, err)
	assert.Equal(t, 0, count, "cast after voting = %d %q %v, want nothing-to-vote", count, outcome, err)
	assert.Equal(t, store.CastNothingToVote, outcome, "cast after voting = %d %q %v, want nothing-to-vote", count, outcome, err)
	// A closed voting accepts no ballot; the confirmation is not consumed.
	sd.voting("closed", "CLOSED", nil)
	sd.question("closed", "q2")
	closedAnswers := voting.BallotAnswers{"a1": {"q2": voting.ChoiceFor}}
	closedID, err := sd.s.SaveConfirmation(ctx, "closed", "u", "hash3", closedAnswers, now.Add(15*time.Minute))
	require.NoError(t, err)
	count, outcome, err = sd.s.CastBallots(ctx, closedID, "closed", "h", "u", closedAnswers, now)
	assert.NoError(t, err, "cast into closed = %d %q %v, want closed", count, outcome, err)
	assert.Equal(t, 0, count, "cast into closed = %d %q %v, want closed", count, outcome, err)
	assert.Equal(t, store.CastClosed, outcome, "cast into closed = %d %q %v, want closed", count, outcome, err)
	pending, err := sd.s.FindConfirmationByTokenHash(ctx, "hash3")
	assert.NoError(t, err, "closed cast consumed the confirmation: %v %v", pending, err)
	assert.NotNil(t, pending, "closed cast consumed the confirmation: %v %v", pending, err)
}

func TestMeetingBallotAndDraftLock(t *testing.T) {
	sd := newSeed(t)
	ctx := context.Background()
	sd.voting("v", "DRAFT", nil)
	sd.question("v", "q1")
	sd.apartment("a1", nil)
	sd.apartment("a2", nil)
	answers := voting.Answers{"q1": voting.ChoiceFor}

	found, err := sd.s.FindVotingByID(ctx, "v")
	require.NoError(t, err)
	stale := found.UpdatedAt.Add(-time.Hour)
	_, outcome, err := sd.s.AddMeetingBallot(ctx, "v", "h", "a1", answers, stale, now)
	assert.NoError(t, err, "stale meeting ballot = %q %v, want changed", outcome, err)
	assert.Equal(t, store.MeetingChanged, outcome, "stale meeting ballot = %q %v, want changed", outcome, err)
	ballotID, outcome, err := sd.s.AddMeetingBallot(ctx, "v", "h", "a1", answers, found.UpdatedAt, now)
	require.NoError(t, err, "meeting ballot = %q %q %v, want added", ballotID, outcome, err)
	require.Equal(t, store.MeetingAdded, outcome, "meeting ballot = %q %q %v, want added", ballotID, outcome, err)
	require.NotEqual(t, "", ballotID, "meeting ballot = %q %q %v, want added", ballotID, outcome, err)
	// The same apartment again is a duplicate ballot.
	found, err = sd.s.FindVotingByID(ctx, "v")
	require.NoError(t, err)
	_, outcome, err = sd.s.AddMeetingBallot(ctx, "v", "h", "a1", answers, found.UpdatedAt, now)
	assert.NoError(t, err, "duplicate meeting ballot = %q %v, want duplicate", outcome, err)
	assert.Equal(t, store.MeetingDuplicate, outcome, "duplicate meeting ballot = %q %v, want duplicate", outcome, err)
	// An apartment of another HOA is unknown here.
	_, outcome, err = sd.s.AddMeetingBallot(ctx, "v", "h", "ghost", answers, found.UpdatedAt, now)
	assert.NoError(t, err, "foreign meeting ballot = %q %v, want unknown-apartment", outcome, err)
	assert.Equal(t, store.MeetingUnknownApartment, outcome, "foreign meeting ballot = %q %v, want unknown-apartment", outcome, err)

	// With a ballot entered, the questions are locked but the title is not.
	outcome2, err := sd.s.UpdateDraftVoting(ctx, "v", voting.Input{
		HoaID: "h", Title: "Nowy tytuł", AllowAbstain: true,
		Questions: []voting.QuestionInput{{Text: "Inne pytanie"}},
	}, now)
	assert.NoError(t, err, "question change = %q %v, want locked", outcome2, err)
	assert.Equal(t, store.UpdateLocked, outcome2, "question change = %q %v, want locked", outcome2, err)
	outcome2, err = sd.s.UpdateDraftVoting(ctx, "v", voting.Input{
		HoaID: "h", Title: "Nowy tytuł", AllowAbstain: true,
		Questions: []voting.QuestionInput{{Text: "q1"}},
	}, now)
	assert.NoError(t, err, "title change = %q %v, want updated", outcome2, err)
	assert.Equal(t, store.UpdateUpdated, outcome2, "title change = %q %v, want updated", outcome2, err)

	// Removal by apartment id works once, only in a draft.
	removed, err := sd.s.DeleteMeetingBallot(ctx, "v", "a1")
	assert.NoError(t, err, "remove by apartment = %v %v, want true", removed, err)
	assert.True(t, removed, "remove by apartment = %v %v, want true", removed, err)
	removed, err = sd.s.DeleteMeetingBallot(ctx, "v", ballotID)
	assert.NoError(t, err, "second remove = %v %v, want false", removed, err)
	assert.False(t, removed, "second remove = %v %v, want false", removed, err)
	// Questions can change again once the ballots are gone.
	outcome2, err = sd.s.UpdateDraftVoting(ctx, "v", voting.Input{
		HoaID: "h", Title: "Nowy tytuł", AllowAbstain: true,
		Questions: []voting.QuestionInput{{Text: "Inne pytanie"}},
	}, now)
	assert.NoError(t, err, "question change after removal = %q %v, want updated", outcome2, err)
	assert.Equal(t, store.UpdateUpdated, outcome2, "question change after removal = %q %v, want updated", outcome2, err)
}

func TestAdminListResultsAndShares(t *testing.T) {
	sd := newSeed(t)
	ctx := context.Background()
	half, quarter := 50.0, 25.0
	sd.apartment("a1", &half)
	sd.apartment("a2", &quarter)
	sd.exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('a3', '3', 'h', true, 'a3', 'a3', now())`)
	later := now.Add(48 * time.Hour)
	sd.voting("draft", "DRAFT", &later)
	sd.voting("active", "ACTIVE", nil)
	sd.voting("closed", "CLOSED", &later)
	sd.question("active", "q1")
	sd.exec(`INSERT INTO "VotingBallot" (id, "votingId", "apartmentId", "userId") VALUES ('b1', 'active', 'a1', 'u')`)
	sd.exec(`INSERT INTO "VotingVote" (id, "ballotId", "questionId", "choice") VALUES ('v1', 'b1', 'q1', 'FOR')`)
	sd.exec(`INSERT INTO "VotingBallot" (id, "votingId", "apartmentId") VALUES ('b2', 'active', 'a2')`)
	sd.exec(`INSERT INTO "VotingVote" (id, "ballotId", "questionId", "choice") VALUES ('v2', 'b2', 'q1', 'AGAINST')`)

	counts, err := sd.s.CountVotingsByStatus(ctx)
	assert.NoError(t, err, "counts = %+v %v", counts, err)
	assert.Equal(t, 1, counts.Draft, "counts = %+v %v", counts, err)
	assert.Equal(t, 1, counts.Active, "counts = %+v %v", counts, err)
	assert.Equal(t, 1, counts.Closed, "counts = %+v %v", counts, err)
	assert.Equal(t, 0, counts.Archived, "counts = %+v %v", counts, err)
	// By deadline: dated votings first, the one without a deadline last.
	list, err := sd.s.ListAdminVotings(ctx, voting.ListQuery{
		SortKey: voting.SortEndsAt, Direction: "asc",
	})
	require.NoError(t, err, "list = %v %+v", err, list)
	require.Equal(t, 3, len(list), "list = %v %+v", err, list)
	assert.Equal(t, "active", list[2].ID, "undated voting should be last, got %s", list[2].ID)
	status := voting.StatusClosed
	list, err = sd.s.ListAdminVotings(ctx, voting.ListQuery{
		Status: &status, SortKey: voting.SortCreatedAt, Direction: "desc",
	})
	assert.NoError(t, err, "filtered list = %+v %v", list, err)
	assert.Equal(t, 1, len(list), "filtered list = %+v %v", list, err)
	assert.Equal(t, "closed", list[0].ID, "filtered list = %+v %v", list, err)

	voteCounts, err := sd.s.CountVoteChoices(ctx, "active")
	require.NoError(t, err, "vote counts = %+v %v", voteCounts, err)
	require.Equal(t, 2, len(voteCounts), "vote counts = %+v %v", voteCounts, err)
	shareRows, participating, err := sd.s.SumSharesByQuestionChoice(ctx, "active")
	require.NoError(t, err)
	hoaShares, err := sd.s.SumHoaShares(ctx, "h")
	require.NoError(t, err)
	assert.Equal(t, 0.75, hoaShares.Total, "hoa shares = %+v, want total 0.75 without 1", hoaShares)
	assert.Equal(t, int64(1), hoaShares.WithoutShare, "hoa shares = %+v, want total 0.75 without 1", hoaShares)
	assert.Equal(t, 0.75, participating, "participating = %v, want 0.75", participating)
	questions, err := sd.s.ListQuestions(ctx, "active")
	require.NoError(t, err)
	results := voting.ToQuestionResults(questions, voteCounts, shareRows, hoaShares.Total)
	assert.Equal(t, 1, len(results), "results = %+v, want one passed FOR", results)
	assert.True(t, results[0].Passed, "results = %+v, want one passed FOR", results)
	assert.Equal(t, 1, results[0].Counts.For, "results = %+v, want one passed FOR", results)

	ballots, err := sd.s.ListVotingBallots(ctx, "active")
	assert.NoError(t, err, "ballots = %+v %v", ballots, err)
	assert.Equal(t, 2, len(ballots), "ballots = %+v %v", ballots, err)
	assert.NotNil(t, ballots[0].User, "ballots = %+v %v", ballots, err)
	assert.Nil(t, ballots[1].User, "ballots = %+v %v", ballots, err)
	voters, err := sd.s.ListEligibleVoters(ctx, "h", "active")
	assert.NoError(t, err, "eligible = %+v %v", voters, err)
	assert.Equal(t, 1, len(voters), "eligible = %+v %v", voters, err)
	assert.True(t, voters[0].Apartments[0].HasBallot, "eligible = %+v %v", voters, err)
	meeting, err := sd.s.ListMeetingApartments(ctx, "h", "draft", "")
	assert.NoError(t, err, "meeting apartments = %+v %v, want 3", meeting, err)
	assert.Equal(t, 3, len(meeting), "meeting apartments = %+v %v, want 3", meeting, err)
	// Tenant side: the active voting is visible, the draft is not.
	visible, err := sd.s.FindTenantVoting(ctx, "u", "active")
	assert.NoError(t, err, "tenant active = %v %v", visible, err)
	assert.NotNil(t, visible, "tenant active = %v %v", visible, err)
	hidden, err := sd.s.FindTenantVoting(ctx, "u", "draft")
	assert.NoError(t, err, "tenant draft = %v %v, want nil", hidden, err)
	assert.Nil(t, hidden, "tenant draft = %v %v, want nil", hidden, err)
	own, err := sd.s.ListOwnBallots(ctx, "u", "active")
	assert.NoError(t, err, "own ballots = %+v %v, want online + meeting", own, err)
	assert.Equal(t, 2, len(own), "own ballots = %+v %v, want online + meeting", own, err)
}
