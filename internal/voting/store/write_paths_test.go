package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func TestCastBallotsRemainingOutcomes(t *testing.T) {
	sd := newSeed(t)
	ctx := context.Background()
	sd.voting("v", "ACTIVE", nil)
	sd.question("v", "q1")
	sd.apartment("a1", nil)
	answers := voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}}

	// A voting that does not exist reads as closed.
	if _, outcome, err := sd.s.CastBallots(ctx, "conf", "missing", "h", "u", answers, now); err != nil || outcome != store.CastClosed {
		t.Errorf("missing voting cast = %q %v, want closed", outcome, err)
	}

	// An active voting past its deadline is closed, confirmation kept.
	past := now.Add(-time.Hour)
	sd.voting("late", "ACTIVE", &past)
	sd.question("late", "q9")
	lateAnswers := voting.BallotAnswers{"a1": {"q9": voting.ChoiceFor}}
	lateID, err := sd.s.SaveConfirmation(ctx, "late", "u", "hash-late", lateAnswers, now.Add(15*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if _, outcome, err := sd.s.CastBallots(ctx, lateID, "late", "h", "u", lateAnswers, now); err != nil || outcome != store.CastClosed {
		t.Errorf("deadline cast = %q %v, want closed", outcome, err)
	}
	if pending, _ := sd.s.FindConfirmationByTokenHash(ctx, "hash-late"); pending == nil {
		t.Error("deadline cast must not consume the confirmation")
	}

	// An answer for an unknown question fails the whole cast.
	badAnswers := voting.BallotAnswers{"a1": {"q-unknown": voting.ChoiceFor}}
	badID, err := sd.s.SaveConfirmation(ctx, "v", "u", "hash-bad", badAnswers, now.Add(15*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if count, outcome, err := sd.s.CastBallots(ctx, badID, "v", "h", "u", badAnswers, now); err == nil || count != 0 || outcome != "" {
		t.Errorf("bad question cast = %d %q %v, want an error", count, outcome, err)
	}
}

func TestCreateVotingAndUpdateNotDraft(t *testing.T) {
	sd := newSeed(t)
	ctx := context.Background()
	input := voting.Input{
		HoaID: "h", Title: "Budżet",
		Questions: []voting.QuestionInput{{Text: "Czy budżet?"}, {Text: "Kiedy?"}},
	}
	id, err := sd.s.CreateVoting(ctx, input, now)
	if err != nil || id == "" {
		t.Fatalf("create = %q %v", id, err)
	}
	found, err := sd.s.FindVotingByID(ctx, id)
	if err != nil || found == nil || len(found.Source.Questions) != 2 {
		t.Fatalf("created = %+v err = %v", found, err)
	}

	// An unknown HOA violates the foreign key.
	bad := input
	bad.HoaID = "missing-hoa"
	if _, err := sd.s.CreateVoting(ctx, bad, now); err == nil {
		t.Error("create with unknown HOA must fail")
	}

	// Updating a missing or non-draft voting reports not-draft.
	sd.voting("live", "ACTIVE", nil)
	sd.question("live", "q1")
	for _, target := range []string{id, "live", "missing"} {
		if target == id {
			// The created voting is a draft: move it live first.
			if _, err := sd.s.ChangeVotingStatus(ctx, id, voting.StatusDraft, voting.StatusActive, now); err != nil {
				t.Fatal(err)
			}
		}
		outcome, err := sd.s.UpdateDraftVoting(ctx, target, input, now)
		if err != nil || outcome != store.UpdateNotDraft {
			t.Errorf("update %s = %q %v, want not-draft", target, outcome, err)
		}
	}
}

func TestListEligibleRecipientsFilters(t *testing.T) {
	sd := newSeed(t)
	ctx := context.Background()
	sd.exec(`INSERT INTO "User" (id, email, status, "updatedAt") VALUES ('outsider', 'o@example.com', 'APPROVED', now())`)
	sd.apartment("a1", nil)

	recipients, err := sd.s.ListEligibleRecipients(ctx, "h", []string{"u", "outsider", "ghost"})
	if err != nil {
		t.Fatal(err)
	}
	if len(recipients) != 1 || recipients[0].ID != "u" {
		t.Errorf("recipients = %+v, want only the HOA owner", recipients)
	}
	if recipients, err := sd.s.ListEligibleRecipients(ctx, "h", nil); err != nil || len(recipients) != 0 {
		t.Errorf("empty ids = %+v %v", recipients, err)
	}
	if recipients, err := sd.s.ListEligibleRecipients(ctx, "elsewhere", []string{"u"}); err != nil || len(recipients) != 0 {
		t.Errorf("foreign hoa = %+v %v", recipients, err)
	}
}

func TestBallotStoreCancelledAndUnknownQuestion(t *testing.T) {
	sd := newSeed(t)
	ctx := context.Background()
	sd.voting("v", "ACTIVE", nil)
	sd.question("v", "q1")
	sd.apartment("a1", nil)
	answers := voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := sd.s.CastBallots(cancelled, "c1", "v", "h", "u", answers, now); err == nil {
		t.Error("cancelled cast must fail")
	}
	if _, _, err := sd.s.AddMeetingBallot(cancelled, "v", "h", "a1", voting.Answers{"q1": voting.ChoiceFor}, now, now); err == nil {
		t.Error("cancelled meeting ballot must fail")
	}

}
