package store_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func seedTenantVoting(t *testing.T) (*store.Votings, context.Context) {
	t.Helper()
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed %q: %v", sql[:50], err)
		}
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
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || active[0].ID != "open" || active[0].QuestionCount != 1 || active[0].BallotCount != 1 {
		t.Errorf("active = %+v", active)
	}

	both, err := s.ListTenantVotings(ctx, "u", []voting.Status{voting.StatusActive, voting.StatusClosed})
	if err != nil || len(both) != 2 {
		t.Errorf("both = %+v %v", both, err)
	}

	none, err := s.ListTenantVotings(ctx, "nobody", []voting.Status{voting.StatusActive})
	if err != nil || len(none) != 0 {
		t.Errorf("nobody = %+v %v", none, err)
	}
}

func TestFindTenantVoting(t *testing.T) {
	s, ctx := seedTenantVoting(t)

	found, err := s.FindTenantVoting(ctx, "u", "open")
	if err != nil || found == nil {
		t.Fatalf("found = %v %v", found, err)
	}
	if len(found.Questions) != 1 || found.Questions[0].Text != "Czy?" {
		t.Errorf("questions = %+v", found.Questions)
	}
	if draft, _ := s.FindTenantVoting(ctx, "u", "draft"); draft != nil {
		t.Errorf("draft must not be tenant-visible: %+v", draft)
	}
	if missing, _ := s.FindTenantVoting(ctx, "u", "nope"); missing != nil {
		t.Errorf("missing = %+v", missing)
	}
	if foreign, _ := s.FindTenantVoting(ctx, "nobody", "open"); foreign != nil {
		t.Errorf("foreign = %+v", foreign)
	}
}

func TestOwnedAndVotableApartments(t *testing.T) {
	s, ctx := seedTenantVoting(t)

	count, err := s.CountOwnedApartments(ctx, "u", "h1")
	if err != nil || count != 2 {
		t.Errorf("owned count = %d %v", count, err)
	}
	if count, _ := s.CountOwnedApartments(ctx, "u", "elsewhere"); count != 0 {
		t.Errorf("foreign owned = %d", count)
	}

	waiting, err := s.ListVotableApartments(ctx, "u", "h1", "open")
	if err != nil || len(waiting) != 1 || waiting[0].ID != "a2" {
		t.Fatalf("waiting = %+v %v", waiting, err)
	}
	if waiting[0].Share == nil || *waiting[0].Share != 0.25 {
		t.Errorf("share = %v", waiting[0].Share)
	}

	owned, err := s.ListOwnedApartmentsByIDs(ctx, "u", "h1", []string{"a1", "a2", "foreign"})
	if err != nil || len(owned) != 2 {
		t.Errorf("owned by ids = %+v %v", owned, err)
	}
}

func TestListOwnBallots(t *testing.T) {
	s, ctx := seedTenantVoting(t)

	ballots, err := s.ListOwnBallots(ctx, "u", "open")
	if err != nil || len(ballots) != 1 {
		t.Fatalf("ballots = %+v %v", ballots, err)
	}
	if len(ballots[0].Votes) != 1 || ballots[0].Votes[0].Choice != voting.ChoiceFor {
		t.Errorf("votes = %+v", ballots[0].Votes)
	}
	if none, _ := s.ListOwnBallots(ctx, "u", "closed"); len(none) != 0 {
		t.Errorf("closed ballots = %+v", none)
	}
}
