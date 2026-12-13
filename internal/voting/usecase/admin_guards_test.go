package usecase_test

import (
	"context"
	"testing"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func draftRaw() map[string]any {
	return map[string]any{
		"hoaId": "h1", "title": "Tytuł",
		"questions": []any{map[string]any{"text": "Pytanie"}},
	}
}

func TestUpdateVotingFailurePaths(t *testing.T) {
	ctx := context.Background()

	store := &fakeStore{findErr: errStoreBoom}
	svc, _ := service(store, true)
	if r := svc.UpdateVoting(ctx, "v1", draftRaw(), now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("find error = %+v", r)
	}

	store = &fakeStore{}
	svc, _ = service(store, true)
	if r := svc.UpdateVoting(ctx, "v1", draftRaw(), now); r.Code != sharedusecase.CodeNotFound {
		t.Errorf("missing = %+v, want not-found", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), hoaErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.UpdateVoting(ctx, "v1", draftRaw(), now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("hoa lookup error = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), hoaMissing: true}
	svc, _ = service(store, true)
	if r := svc.UpdateVoting(ctx, "v1", draftRaw(), now); r.OK || r.Message != "HOA not found" {
		t.Errorf("unknown hoa = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), updateErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.UpdateVoting(ctx, "v1", draftRaw(), now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("update error = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), updateOut: votingstore.UpdateLocked}
	svc, _ = service(store, true)
	if r := svc.UpdateVoting(ctx, "v1", draftRaw(), now); r.OK || r.Message != "This voting has meeting ballots. Remove them to change the HOA, questions or abstain blocking" {
		t.Errorf("locked = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), updateOut: votingstore.UpdateNotDraft}
	svc, _ = service(store, true)
	if r := svc.UpdateVoting(ctx, "v1", draftRaw(), now); r.OK || r.Message != "The voting was changed in the meantime" {
		t.Errorf("conflict = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil)}
	svc, _ = service(store, true)
	if r := svc.UpdateVoting(ctx, "v1", draftRaw(), now); !r.OK || r.Data.ID != "v1" {
		t.Errorf("updated = %+v", r)
	}
}

func TestDeleteAndChangeStatusFailurePaths(t *testing.T) {
	ctx := context.Background()

	store := &fakeStore{findErr: errStoreBoom}
	svc, _ := service(store, true)
	if r := svc.DeleteVoting(ctx, "v1"); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("delete find error = %+v", r)
	}
	if r := svc.ChangeStatus(ctx, "v1", "ACTIVE", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("change find error = %+v", r)
	}

	store = &fakeStore{}
	svc, _ = service(store, true)
	if r := svc.DeleteVoting(ctx, "v1"); r.Code != sharedusecase.CodeNotFound {
		t.Errorf("delete missing = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), deleteDraftErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.DeleteVoting(ctx, "v1"); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("delete error = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil)}
	svc, _ = service(store, true)
	if r := svc.DeleteVoting(ctx, "v1"); r.OK || r.Code != sharedusecase.CodeFailed || r.Message != "The voting was changed in the meantime" {
		t.Errorf("delete conflict = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), changeErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.ChangeStatus(ctx, "v1", "ACTIVE", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("change error = %+v", r)
	}
}

func TestMeetingBallotPaths(t *testing.T) {
	ctx := context.Background()
	answers := map[string]any{"q1": "FOR"}

	store := &fakeStore{voting: adminVoting(voting.StatusDraft, nil)}
	svc, _ := service(store, true)
	if r := svc.AddMeetingBallot(ctx, "v1", "", answers, now); r.OK || r.Message != "Choose an active apartment of this HOA" {
		t.Errorf("empty apartment = %+v", r)
	}
	if r := svc.AddMeetingBallot(ctx, "v1", "a1", answers, now); !r.OK {
		t.Errorf("added = %+v", r)
	}

	store = &fakeStore{findErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.AddMeetingBallot(ctx, "v1", "a1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("find error = %+v", r)
	}

	store = &fakeStore{}
	svc, _ = service(store, true)
	if r := svc.AddMeetingBallot(ctx, "v1", "a1", answers, now); r.Code != sharedusecase.CodeNotFound {
		t.Errorf("missing = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusActive, nil)}
	svc, _ = service(store, true)
	if r := svc.AddMeetingBallot(ctx, "v1", "a1", answers, now); r.OK || r.Message != "Meeting ballots can be changed only in a draft" {
		t.Errorf("not draft = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil)}
	svc, _ = service(store, true)
	if r := svc.AddMeetingBallot(ctx, "v1", "a1", map[string]any{"qX": "FOR"}, now); r.OK {
		t.Errorf("unknown question = %+v", r)
	}

	for outcome, message := range map[votingstore.AddMeetingBallotResult]string{
		votingstore.MeetingUnknownApartment: "Choose an active apartment of this HOA",
		votingstore.MeetingDuplicate:        "A ballot has already been cast for this apartment",
		votingstore.MeetingChanged:          "The voting was changed in the meantime. Try again",
	} {
		store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), meetingOutcome: outcome}
		svc, _ = service(store, true)
		if r := svc.AddMeetingBallot(ctx, "v1", "a1", answers, now); r.OK || r.Message != message {
			t.Errorf("outcome %s = %+v, want %q", outcome, r, message)
		}
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), meetingErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.AddMeetingBallot(ctx, "v1", "a1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("store error = %+v", r)
	}

	// Removal: gone, missing and failing all answer distinctly.
	store = &fakeStore{}
	svc, _ = service(store, true)
	if r := svc.RemoveMeetingBallot(ctx, "v1", "b1"); !r.OK {
		t.Errorf("removed = %+v", r)
	}
	store.meetingDeleteSet, store.meetingDeleteOK = true, false
	if r := svc.RemoveMeetingBallot(ctx, "v1", "b1"); r.Code != sharedusecase.CodeNotFound || r.Message != "Meeting ballot not found in a draft" {
		t.Errorf("not removed = %+v", r)
	}
	store.meetingDeleteErr = errStoreBoom
	if r := svc.RemoveMeetingBallot(ctx, "v1", "b1"); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("remove error = %+v", r)
	}
}
