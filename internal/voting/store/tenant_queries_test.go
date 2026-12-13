package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/store"

	"github.com/stretchr/testify/assert"
)

func seedTenantVoting(t *testing.T) (*store.Votings, context.Context) {
	t.Helper()
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed %q: %v", sql[:50], err)
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA One', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive",
		"externalApartmentId", "externalOwnerId", "shareNumerator", "shareDenominator", "updatedAt")
		VALUES ($1, '1', 'h1', 'u', true, $1, $1, 1, 4, now())`
	exec(apartment, "a1")
	exec(apartment, "a2")
	votingRow := `INSERT INTO "Voting" (id, "hoaId", title, status, "endsAt", "updatedAt") VALUES ($1, 'h1', $1, $2, $3, now())`
	exec(votingRow, "open", "ACTIVE", nil)
	exec(votingRow, "closed", "CLOSED", nil)
	exec(votingRow, "draft", "DRAFT", nil)
	exec(`INSERT INTO "VotingQuestion" (id, "votingId", position, text) VALUES ('q1', 'open', 0, 'Czy?')`)
	exec(`INSERT INTO "VotingBallot" (id, "votingId", "apartmentId", "userId") VALUES ('b1', 'open', 'a1', 'u')`)
	exec(`INSERT INTO "VotingVote" (id, "ballotId", "questionId", choice) VALUES ('vv1', 'b1', 'q1', 'FOR')`)
	return store.NewVotings(db), ctx
}

func TestListTenantVotings(t *testing.T) {
	s, ctx := seedTenantVoting(t)

	active, err := s.ListTenantVotings(ctx, "u", []voting.Status{voting.StatusActive})
	require.NoError(t, err)
	assert.Equal(t, 1, len(active), "active = %+v", active)
	assert.Equal(t, "open", active[0].ID, "active = %+v", active)
	assert.Equal(t, 1, active[0].QuestionCount, "active = %+v", active)
	assert.Equal(t, 1, active[0].BallotCount, "active = %+v", active)

	both, err := s.ListTenantVotings(ctx, "u", []voting.Status{voting.StatusActive, voting.StatusClosed})
	assert.NoError(t, err, "both = %+v %v", both, err)
	assert.Equal(t, 2, len(both), "both = %+v %v", both, err)

	none, err := s.ListTenantVotings(ctx, "nobody", []voting.Status{voting.StatusActive})
	assert.NoError(t, err, "nobody = %+v %v", none, err)
	assert.Equal(t, 0, len(none), "nobody = %+v %v", none, err)
}

func TestFindTenantVoting(t *testing.T) {
	s, ctx := seedTenantVoting(t)

	found, err := s.FindTenantVoting(ctx, "u", "open")
	require.NoError(t, err, "found = %v %v", found, err)
	require.NotNil(t, found, "found = %v %v", found, err)
	assert.Equal(t, 1, len(found.Questions), "questions = %+v", found.Questions)
	assert.Equal(t, "Czy?", found.Questions[0].Text, "questions = %+v", found.Questions)
	draft, _ := s.FindTenantVoting(ctx, "u", "draft")
	assert.Nil(t, draft, "draft must not be tenant-visible: %+v", draft)
	missing, _ := s.FindTenantVoting(ctx, "u", "nope")
	assert.Nil(t, missing, "missing = %+v", missing)
	foreign, _ := s.FindTenantVoting(ctx, "nobody", "open")
	assert.Nil(t, foreign, "foreign = %+v", foreign)
}

func TestOwnedAndVotableApartments(t *testing.T) {
	s, ctx := seedTenantVoting(t)

	count, err := s.CountOwnedApartments(ctx, "u", "h1")
	assert.NoError(t, err, "owned count = %d %v", count, err)
	assert.Equal(t, 2, count, "owned count = %d %v", count, err)
	count, _ = s.CountOwnedApartments(ctx, "u", "elsewhere")
	assert.Equal(t, 0, count, "foreign owned = %d", count)

	waiting, err := s.ListVotableApartments(ctx, "u", "h1", "open")
	require.NoError(t, err, "waiting = %+v %v", waiting, err)
	require.Equal(t, 1, len(waiting), "waiting = %+v %v", waiting, err)
	require.Equal(t, "a2", waiting[0].ID, "waiting = %+v %v", waiting, err)
	assert.NotNil(t, waiting[0].Share, "share = %v", waiting[0].Share)
	assert.Equal(t, 0.25, *waiting[0].Share, "share = %v", waiting[0].Share)

	owned, err := s.ListOwnedApartmentsByIDs(ctx, "u", "h1", []string{"a1", "a2", "foreign"})
	assert.NoError(t, err, "owned by ids = %+v %v", owned, err)
	assert.Equal(t, 2, len(owned), "owned by ids = %+v %v", owned, err)
}

func TestListOwnBallots(t *testing.T) {
	s, ctx := seedTenantVoting(t)

	ballots, err := s.ListOwnBallots(ctx, "u", "open")
	require.NoError(t, err, "ballots = %+v %v", ballots, err)
	require.Equal(t, 1, len(ballots), "ballots = %+v %v", ballots, err)
	assert.Equal(t, 1, len(ballots[0].Votes), "votes = %+v", ballots[0].Votes)
	assert.Equal(t, voting.ChoiceFor, ballots[0].Votes[0].Choice, "votes = %+v", ballots[0].Votes)
	none, _ := s.ListOwnBallots(ctx, "u", "closed")
	assert.Equal(t, 0, len(none), "closed ballots = %+v", none)
}
