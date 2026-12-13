package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func draftInput() voting.InputRequest {
	return voting.InputRequest{
		HoaID: "h1", Title: "Tytuł",
		Questions: []voting.QuestionInput{{Text: "Pytanie"}},
	}
}

func TestUpdateVotingFailurePaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store := &fakeStore{findErr: errStoreBoom}
	svc, _ := service(store, true)
	r := svc.UpdateVoting(ctx, "v1", draftInput(), now)
	assert.False(t, r.OK, "find error = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "find error = %+v", r)

	store = &fakeStore{}
	svc, _ = service(store, true)
	r = svc.UpdateVoting(ctx, "v1", draftInput(), now)
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "missing = %+v, want not-found", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), hoaErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.UpdateVoting(ctx, "v1", draftInput(), now)
	assert.False(t, r.OK, "hoa lookup error = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "hoa lookup error = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), hoaMissing: true}
	svc, _ = service(store, true)
	r = svc.UpdateVoting(ctx, "v1", draftInput(), now)
	assert.False(t, r.OK, "unknown hoa = %+v", r)
	assert.Equal(t, "HOA not found", r.Message, "unknown hoa = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), updateErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.UpdateVoting(ctx, "v1", draftInput(), now)
	assert.False(t, r.OK, "update error = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "update error = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), updateOut: votingstore.UpdateLocked}
	svc, _ = service(store, true)
	r = svc.UpdateVoting(ctx, "v1", draftInput(), now)
	assert.False(t, r.OK, "locked = %+v", r)
	assert.Equal(t, "This voting has meeting ballots. Remove them to change the HOA, questions or abstain blocking", r.Message, "locked = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), updateOut: votingstore.UpdateNotDraft}
	svc, _ = service(store, true)
	r = svc.UpdateVoting(ctx, "v1", draftInput(), now)
	assert.False(t, r.OK, "conflict = %+v", r)
	assert.Equal(t, "The voting was changed in the meantime", r.Message, "conflict = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil)}
	svc, _ = service(store, true)
	r = svc.UpdateVoting(ctx, "v1", draftInput(), now)
	assert.True(t, r.OK, "updated = %+v", r)
	assert.Equal(t, "v1", r.Data.ID, "updated = %+v", r)
}

func TestDeleteAndChangeStatusFailurePaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store := &fakeStore{findErr: errStoreBoom}
	svc, _ := service(store, true)
	r := svc.DeleteVoting(ctx, "v1")
	assert.False(t, r.OK, "delete find error = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "delete find error = %+v", r)
	r2 := svc.ChangeStatus(ctx, "v1", "ACTIVE", now)
	assert.False(t, r2.OK, "change find error = %+v", r2)
	assert.Equal(t, sharedusecase.CodeFailed, r2.Code, "change find error = %+v", r2)

	store = &fakeStore{}
	svc, _ = service(store, true)
	r = svc.DeleteVoting(ctx, "v1")
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "delete missing = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), deleteDraftErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.DeleteVoting(ctx, "v1")
	assert.False(t, r.OK, "delete error = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "delete error = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil)}
	svc, _ = service(store, true)
	r = svc.DeleteVoting(ctx, "v1")
	assert.False(t, r.OK, "delete conflict = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "delete conflict = %+v", r)
	assert.Equal(t, "The voting was changed in the meantime", r.Message, "delete conflict = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), changeErr: errStoreBoom}
	svc, _ = service(store, true)
	r22 := svc.ChangeStatus(ctx, "v1", "ACTIVE", now)
	assert.False(t, r22.OK, "change error = %+v", r22)
	assert.Equal(t, sharedusecase.CodeFailed, r22.Code, "change error = %+v", r22)
}

func TestMeetingBallotPaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	answers := voting.Answers{"q1": voting.ChoiceFor}

	store := &fakeStore{voting: adminVoting(voting.StatusDraft, nil)}
	svc, _ := service(store, true)
	r := svc.AddMeetingBallot(ctx, "v1", "", answers, now)
	assert.False(t, r.OK, "empty apartment = %+v", r)
	assert.Equal(t, "Choose an active apartment of this HOA", r.Message, "empty apartment = %+v", r)
	r = svc.AddMeetingBallot(ctx, "v1", "a1", answers, now)
	assert.True(t, r.OK, "added = %+v", r)

	store = &fakeStore{findErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.AddMeetingBallot(ctx, "v1", "a1", answers, now)
	assert.False(t, r.OK, "find error = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "find error = %+v", r)

	store = &fakeStore{}
	svc, _ = service(store, true)
	r = svc.AddMeetingBallot(ctx, "v1", "a1", answers, now)
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "missing = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusActive, nil)}
	svc, _ = service(store, true)
	r = svc.AddMeetingBallot(ctx, "v1", "a1", answers, now)
	assert.False(t, r.OK, "not draft = %+v", r)
	assert.Equal(t, "Meeting ballots can be changed only in a draft", r.Message, "not draft = %+v", r)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil)}
	svc, _ = service(store, true)
	r = svc.AddMeetingBallot(ctx, "v1", "a1", voting.Answers{"qX": voting.ChoiceFor}, now)
	assert.False(t, r.OK, "unknown question = %+v", r)

	for outcome, message := range map[votingstore.AddMeetingBallotResult]string{
		votingstore.MeetingUnknownApartment: "Choose an active apartment of this HOA",
		votingstore.MeetingDuplicate:        "A ballot has already been cast for this apartment",
		votingstore.MeetingChanged:          "The voting was changed in the meantime. Try again",
	} {
		store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), meetingOutcome: outcome}
		svc, _ = service(store, true)
		r := svc.AddMeetingBallot(ctx, "v1", "a1", answers, now)
		assert.False(t, r.OK, "outcome %s = %+v, want %q", outcome, r, message)
		assert.Equal(t, message, r.Message, "outcome %s = %+v, want %q", outcome, r, message)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), meetingErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.AddMeetingBallot(ctx, "v1", "a1", answers, now)
	assert.False(t, r.OK, "store error = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "store error = %+v", r)

	// Removal: gone, missing and failing all answer distinctly.
	store = &fakeStore{}
	svc, _ = service(store, true)
	r = svc.RemoveMeetingBallot(ctx, "v1", "b1")
	assert.True(t, r.OK, "removed = %+v", r)
	store.meetingDeleteSet, store.meetingDeleteOK = true, false
	r = svc.RemoveMeetingBallot(ctx, "v1", "b1")
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "not removed = %+v", r)
	assert.Equal(t, "Meeting ballot not found in a draft", r.Message, "not removed = %+v", r)
	store.meetingDeleteErr = errStoreBoom
	r = svc.RemoveMeetingBallot(ctx, "v1", "b1")
	assert.False(t, r.OK, "remove error = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "remove error = %+v", r)
}
