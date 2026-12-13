package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func pendingConfirmation(owner string) *votingstore.Confirmation {
	return &votingstore.Confirmation{
		ID: "c1", VotingID: "v1", UserID: owner,
		Answers:   voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}},
		ExpiresAt: now.Add(15 * time.Minute),
	}
}

func TestConfirmVoteOutcomes(t *testing.T) {
	ctx := context.Background()
	token, err := voting.GenerateConfirmationToken()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		outcome votingstore.CastResult
		code    sharedusecase.Code
		message string
	}{
		{"closed", votingstore.CastClosed, sharedusecase.CodeInvalid, "The voting has ended"},
		{"consumed", votingstore.CastConsumed, sharedusecase.CodeInvalid, "The link is invalid, expired or already used. Request a new one"},
		{"duplicate", votingstore.CastDuplicate, sharedusecase.CodeFailed, "You have already voted for all your apartments"},
		{"nothing to vote", votingstore.CastNothingToVote, sharedusecase.CodeInvalid, "You have already voted for all your apartments"},
	}
	for _, tc := range cases {
		store := &fakeStore{tenant: openVoting(true), votable: votable(), pending: pendingConfirmation("u"), castCount: 1, castOutcome: tc.outcome}
		svc, _ := service(store, true)
		result := svc.ConfirmVote(ctx, "u", token, true, now)
		if result.OK || result.Code != tc.code || result.Message != tc.message {
			t.Errorf("%s: %+v, want %s %q", tc.name, result, tc.code, tc.message)
		}
	}

	store := &fakeStore{tenant: openVoting(true), votable: votable(), pending: pendingConfirmation("u"), castErr: errors.New("store down")}
	svc, _ := service(store, true)
	if result := svc.ConfirmVote(ctx, "u", token, true, now); result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("cast error = %+v, want failed", result)
	}
}

func TestResolveLinkSuccessAndFailures(t *testing.T) {
	ctx := context.Background()
	token, err := voting.GenerateConfirmationToken()
	if err != nil {
		t.Fatal(err)
	}

	// Happy path: the link view shows the voting and the voter's answers.
	store := &fakeStore{tenant: openVoting(true), votable: votable(), pending: pendingConfirmation("u")}
	svc, _ := service(store, true)
	result := svc.ResolveLink(ctx, "u", token, now)
	if !result.OK || result.Data.Voting.ID != "v1" || len(result.Data.Ballots) != 1 {
		t.Fatalf("resolve = %+v", result)
	}
	ballot := result.Data.Ballots[0]
	if ballot.ApartmentID != "a1" || ballot.Answers["q1"] != voting.ChoiceFor || ballot.Apartment == "" {
		t.Errorf("ballot = %+v", ballot)
	}

	// Store failure reading the confirmation.
	store = &fakeStore{pendingErr: errors.New("down")}
	svc, _ = service(store, true)
	if r := svc.ResolveLink(ctx, "u", token, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("pending error = %+v", r)
	}

	// Unreadable stored answers refuse the link and drop it.
	broken := pendingConfirmation("u")
	broken.Answers = voting.BallotAnswers{"a1": {"q-unknown": voting.ChoiceFor}}
	store = &fakeStore{tenant: openVoting(true), votable: votable(), pending: broken}
	svc, _ = service(store, true)
	if r := svc.ResolveLink(ctx, "u", token, now); r.OK || len(store.deleted) != 1 {
		t.Errorf("unreadable answers = %+v deleted=%v", r, store.deleted)
	}

	// Missing answers are unreadable too; a failing delete is only logged.
	empty := pendingConfirmation("u")
	empty.Answers = nil
	store = &fakeStore{tenant: openVoting(true), votable: votable(), pending: empty, deleteErr: errors.New("down")}
	svc, _ = service(store, true)
	if r := svc.ResolveLink(ctx, "u", token, now); r.OK {
		t.Errorf("missing answers = %+v", r)
	}

	// Owned-apartment lookup failure.
	store = &fakeStore{tenant: openVoting(true), votable: votable(), pending: pendingConfirmation("u"), ownedErr: errors.New("down")}
	svc, _ = service(store, true)
	if r := svc.ResolveLink(ctx, "u", token, now); r.OK {
		t.Errorf("owned lookup failure = %+v", r)
	}

	// Expired link whose removal fails still refuses cleanly.
	expired := pendingConfirmation("u")
	expired.ExpiresAt = now.Add(-time.Minute)
	store = &fakeStore{tenant: openVoting(true), votable: votable(), pending: expired, deleteErr: errors.New("down")}
	svc, _ = service(store, true)
	if r := svc.ResolveLink(ctx, "u", token, now); r.OK {
		t.Errorf("expired with failing delete = %+v", r)
	}
}
