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

func TestConfirmationLifecycle(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed: %v", err)
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	exec(`INSERT INTO "Voting" (id, "hoaId", title, status, "updatedAt") VALUES ('v1', 'h1', 'Budżet', 'ACTIVE', now())`)

	s := store.NewVotings(db)
	now := time.Now().UTC().Truncate(time.Millisecond)
	answers := voting.BallotAnswers{"apt-1": {"q1": voting.ChoiceFor}}

	id, err := s.SaveConfirmation(ctx, "v1", "u", "hash-1", answers, now.Add(time.Hour))
	require.NoError(t, err, "save = %q %v", id, err)
	require.NotEqual(t, "", id, "save = %q %v", id, err)
	recent, err := s.FindRecentConfirmation(ctx, "u", now.Add(-time.Minute))
	require.NoError(t, err, "recent = %v %v", recent, err)
	require.NotNil(t, recent, "recent = %v %v", recent, err)
	none, err := s.FindRecentConfirmation(ctx, "u", now.Add(time.Hour))
	assert.NoError(t, err, "stale window = %v %v, want nil", none, err)
	assert.Nil(t, none, "stale window = %v %v, want nil", none, err)
	none, err = s.FindRecentConfirmation(ctx, "nobody", now.Add(-time.Hour))
	assert.NoError(t, err, "unknown user = %v %v", none, err)
	assert.Nil(t, none, "unknown user = %v %v", none, err)

	found, err := s.FindConfirmationByTokenHash(ctx, "hash-1")
	require.NoError(t, err, "by hash = %+v %v", found, err)
	require.NotNil(t, found, "by hash = %+v %v", found, err)
	require.Equal(t, id, found.ID, "by hash = %+v %v", found, err)
	require.Equal(t, "v1", found.VotingID, "by hash = %+v %v", found, err)
	require.Equal(t, voting.ChoiceFor, found.Answers["apt-1"]["q1"], "by hash = %+v %v", found, err)

	// Saving again replaces the previous pending ballot of the voting.
	id2, err := s.SaveConfirmation(ctx, "v1", "u", "hash-2", answers, now.Add(time.Hour))
	require.NoError(t, err, "replace save = %q %v", id2, err)
	require.NotEqual(t, "", id2, "replace save = %q %v", id2, err)
	require.NotEqual(t, id, id2, "replace save = %q %v", id2, err)
	old, _ := s.FindConfirmationByTokenHash(ctx, "hash-1")
	assert.Nil(t, old, "replaced confirmation still found: %+v", old)

	err = s.DeleteConfirmation(ctx, id2)
	require.NoError(t, err)
	gone, _ := s.FindConfirmationByTokenHash(ctx, "hash-2")
	assert.Nil(t, gone, "deleted confirmation still found: %+v", gone)
	err = s.DeleteConfirmation(ctx, id2)
	assert.NoError(t, err, "second delete = %v", err)
}
