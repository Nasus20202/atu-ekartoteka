package store_test

import (
	"context"
	"testing"
	"time"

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
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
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
	if err != nil {
		t.Fatal(err)
	}
	count, outcome, err := sd.s.CastBallots(ctx, confirmationID, "v", "h", "u", answers, now)
	if err != nil || count != 1 || outcome != store.CastOK {
		t.Fatalf("cast = %d %q %v, want 1 ok", count, outcome, err)
	}
	// The link is single-use: the confirmation row is gone.
	count, outcome, err = sd.s.CastBallots(ctx, confirmationID, "v", "h", "u", answers, now)
	if err != nil || count != 0 || outcome != store.CastConsumed {
		t.Errorf("second cast = %d %q %v, want consumed", count, outcome, err)
	}
	// A fresh confirmation for the same apartment has nothing left to vote.
	secondID, err := sd.s.SaveConfirmation(ctx, "v", "u", "hash2", answers, now.Add(15*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	count, outcome, err = sd.s.CastBallots(ctx, secondID, "v", "h", "u", answers, now)
	if err != nil || count != 0 || outcome != store.CastNothingToVote {
		t.Errorf("cast after voting = %d %q %v, want nothing-to-vote", count, outcome, err)
	}
	// A closed voting accepts no ballot; the confirmation is not consumed.
	sd.voting("closed", "CLOSED", nil)
	sd.question("closed", "q2")
	closedAnswers := voting.BallotAnswers{"a1": {"q2": voting.ChoiceFor}}
	closedID, err := sd.s.SaveConfirmation(ctx, "closed", "u", "hash3", closedAnswers, now.Add(15*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	count, outcome, err = sd.s.CastBallots(ctx, closedID, "closed", "h", "u", closedAnswers, now)
	if err != nil || count != 0 || outcome != store.CastClosed {
		t.Errorf("cast into closed = %d %q %v, want closed", count, outcome, err)
	}
	pending, err := sd.s.FindConfirmationByTokenHash(ctx, "hash3")
	if err != nil || pending == nil {
		t.Errorf("closed cast consumed the confirmation: %v %v", pending, err)
	}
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
	if err != nil {
		t.Fatal(err)
	}
	stale := found.UpdatedAt.Add(-time.Hour)
	if _, outcome, err := sd.s.AddMeetingBallot(ctx, "v", "h", "a1", answers, stale, now); err != nil || outcome != store.MeetingChanged {
		t.Errorf("stale meeting ballot = %q %v, want changed", outcome, err)
	}
	ballotID, outcome, err := sd.s.AddMeetingBallot(ctx, "v", "h", "a1", answers, found.UpdatedAt, now)
	if err != nil || outcome != store.MeetingAdded || ballotID == "" {
		t.Fatalf("meeting ballot = %q %q %v, want added", ballotID, outcome, err)
	}
	// The same apartment again is a duplicate ballot.
	found, err = sd.s.FindVotingByID(ctx, "v")
	if err != nil {
		t.Fatal(err)
	}
	if _, outcome, err := sd.s.AddMeetingBallot(ctx, "v", "h", "a1", answers, found.UpdatedAt, now); err != nil || outcome != store.MeetingDuplicate {
		t.Errorf("duplicate meeting ballot = %q %v, want duplicate", outcome, err)
	}
	// An apartment of another HOA is unknown here.
	if _, outcome, err := sd.s.AddMeetingBallot(ctx, "v", "h", "ghost", answers, found.UpdatedAt, now); err != nil || outcome != store.MeetingUnknownApartment {
		t.Errorf("foreign meeting ballot = %q %v, want unknown-apartment", outcome, err)
	}

	// With a ballot entered, the questions are locked but the title is not.
	outcome2, err := sd.s.UpdateDraftVoting(ctx, "v", voting.Input{
		HoaID: "h", Title: "Nowy tytuł", AllowAbstain: true,
		Questions: []voting.QuestionInput{{Text: "Inne pytanie"}},
	}, now)
	if err != nil || outcome2 != store.UpdateLocked {
		t.Errorf("question change = %q %v, want locked", outcome2, err)
	}
	outcome2, err = sd.s.UpdateDraftVoting(ctx, "v", voting.Input{
		HoaID: "h", Title: "Nowy tytuł", AllowAbstain: true,
		Questions: []voting.QuestionInput{{Text: "q1"}},
	}, now)
	if err != nil || outcome2 != store.UpdateUpdated {
		t.Errorf("title change = %q %v, want updated", outcome2, err)
	}

	// Removal by apartment id works once, only in a draft.
	removed, err := sd.s.DeleteMeetingBallot(ctx, "v", "a1")
	if err != nil || !removed {
		t.Errorf("remove by apartment = %v %v, want true", removed, err)
	}
	removed, err = sd.s.DeleteMeetingBallot(ctx, "v", ballotID)
	if err != nil || removed {
		t.Errorf("second remove = %v %v, want false", removed, err)
	}
	// Questions can change again once the ballots are gone.
	outcome2, err = sd.s.UpdateDraftVoting(ctx, "v", voting.Input{
		HoaID: "h", Title: "Nowy tytuł", AllowAbstain: true,
		Questions: []voting.QuestionInput{{Text: "Inne pytanie"}},
	}, now)
	if err != nil || outcome2 != store.UpdateUpdated {
		t.Errorf("question change after removal = %q %v, want updated", outcome2, err)
	}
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
	if err != nil || counts.Draft != 1 || counts.Active != 1 || counts.Closed != 1 || counts.Archived != 0 {
		t.Errorf("counts = %+v %v", counts, err)
	}
	// By deadline: dated votings first, the one without a deadline last.
	list, err := sd.s.ListAdminVotings(ctx, voting.ListQuery{
		SortKey: voting.SortEndsAt, Direction: "asc",
	})
	if err != nil || len(list) != 3 {
		t.Fatalf("list = %v %+v", err, list)
	}
	if list[2].ID != "active" {
		t.Errorf("undated voting should be last, got %s", list[2].ID)
	}
	status := voting.StatusClosed
	list, err = sd.s.ListAdminVotings(ctx, voting.ListQuery{
		Status: &status, SortKey: voting.SortCreatedAt, Direction: "desc",
	})
	if err != nil || len(list) != 1 || list[0].ID != "closed" {
		t.Errorf("filtered list = %+v %v", list, err)
	}

	voteCounts, err := sd.s.CountVoteChoices(ctx, "active")
	if err != nil || len(voteCounts) != 2 {
		t.Fatalf("vote counts = %+v %v", voteCounts, err)
	}
	shareRows, participating, err := sd.s.SumSharesByQuestionChoice(ctx, "active")
	if err != nil {
		t.Fatal(err)
	}
	hoaShares, err := sd.s.SumHoaShares(ctx, "h")
	if err != nil {
		t.Fatal(err)
	}
	if hoaShares.Total != 0.75 || hoaShares.WithoutShare != 1 {
		t.Errorf("hoa shares = %+v, want total 0.75 without 1", hoaShares)
	}
	if participating != 0.75 {
		t.Errorf("participating = %v, want 0.75", participating)
	}
	questions, err := sd.s.ListQuestions(ctx, "active")
	if err != nil {
		t.Fatal(err)
	}
	results := voting.ToQuestionResults(questions, voteCounts, shareRows, hoaShares.Total)
	if len(results) != 1 || !results[0].Passed || results[0].Counts.For != 1 {
		t.Errorf("results = %+v, want one passed FOR", results)
	}

	ballots, err := sd.s.ListVotingBallots(ctx, "active")
	if err != nil || len(ballots) != 2 || ballots[0].User == nil || ballots[1].User != nil {
		t.Errorf("ballots = %+v %v", ballots, err)
	}
	voters, err := sd.s.ListEligibleVoters(ctx, "h", "active")
	if err != nil || len(voters) != 1 || !voters[0].Apartments[0].HasBallot {
		t.Errorf("eligible = %+v %v", voters, err)
	}
	meeting, err := sd.s.ListMeetingApartments(ctx, "h", "draft", "")
	if err != nil || len(meeting) != 3 {
		t.Errorf("meeting apartments = %+v %v, want 3", meeting, err)
	}
	// Tenant side: the active voting is visible, the draft is not.
	visible, err := sd.s.FindTenantVoting(ctx, "u", "active")
	if err != nil || visible == nil {
		t.Errorf("tenant active = %v %v", visible, err)
	}
	if hidden, err := sd.s.FindTenantVoting(ctx, "u", "draft"); err != nil || hidden != nil {
		t.Errorf("tenant draft = %v %v, want nil", hidden, err)
	}
	own, err := sd.s.ListOwnBallots(ctx, "u", "active")
	if err != nil || len(own) != 2 {
		t.Errorf("own ballots = %+v %v, want online + meeting", own, err)
	}
}
