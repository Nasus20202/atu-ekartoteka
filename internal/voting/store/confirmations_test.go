package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func TestConfirmationLifecycle(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	exec(`INSERT INTO "Voting" (id, "hoaId", title, status, "updatedAt") VALUES ('v1', 'h1', 'Budżet', 'ACTIVE', now())`)

	s := store.NewVotings(db)
	now := time.Now().UTC().Truncate(time.Millisecond)
	answers := voting.BallotAnswers{"apt-1": {"q1": voting.ChoiceFor}}

	id, err := s.SaveConfirmation(ctx, "v1", "u", "hash-1", answers, now.Add(time.Hour))
	if err != nil || id == "" {
		t.Fatalf("save = %q %v", id, err)
	}
	recent, err := s.FindRecentConfirmation(ctx, "u", now.Add(-time.Minute))
	if err != nil || recent == nil {
		t.Fatalf("recent = %v %v", recent, err)
	}
	if none, err := s.FindRecentConfirmation(ctx, "u", now.Add(time.Hour)); err != nil || none != nil {
		t.Errorf("stale window = %v %v, want nil", none, err)
	}
	if none, err := s.FindRecentConfirmation(ctx, "nobody", now.Add(-time.Hour)); err != nil || none != nil {
		t.Errorf("unknown user = %v %v", none, err)
	}

	found, err := s.FindConfirmationByTokenHash(ctx, "hash-1")
	if err != nil || found == nil || found.ID != id || found.VotingID != "v1" || found.Answers["apt-1"]["q1"] != voting.ChoiceFor {
		t.Fatalf("by hash = %+v %v", found, err)
	}

	// Saving again replaces the previous pending ballot of the voting.
	id2, err := s.SaveConfirmation(ctx, "v1", "u", "hash-2", answers, now.Add(time.Hour))
	if err != nil || id2 == "" || id2 == id {
		t.Fatalf("replace save = %q %v", id2, err)
	}
	if old, _ := s.FindConfirmationByTokenHash(ctx, "hash-1"); old != nil {
		t.Errorf("replaced confirmation still found: %+v", old)
	}

	if err := s.DeleteConfirmation(ctx, id2); err != nil {
		t.Fatal(err)
	}
	if gone, _ := s.FindConfirmationByTokenHash(ctx, "hash-2"); gone != nil {
		t.Errorf("deleted confirmation still found: %+v", gone)
	}
	if err := s.DeleteConfirmation(ctx, id2); err != nil {
		t.Errorf("second delete = %v", err)
	}
}
