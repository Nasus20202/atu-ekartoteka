package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"
)

func TestAdminDetailFailureStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, stage := range []string{"counts", "shares", "hoaShares", "ballots", "eligible", "hoaApartments", "meetingApartments"} {
		store := &fakeStore{voting: adminVoting(voting.StatusDraft, nil), failStage: stage}
		svc, _ := service(store, true)
		r := svc.AdminDetail(ctx, "v1")
		assert.False(t, r.OK, "stage %s: %+v, want failed", stage, r)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code, "stage %s: %+v, want failed", stage, r)
	}

	store := &fakeStore{findErr: errStoreBoom}
	svc, _ := service(store, true)
	r := svc.AdminDetail(ctx, "v1")
	assert.False(t, r.OK, "find failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "find failure = %+v", r)
	r2 := svc.ListMeetingApartments(ctx, "v1", "")
	assert.False(t, r2.OK, "picker find failure = %+v", r2)
	assert.Equal(t, sharedusecase.CodeFailed, r2.Code, "picker find failure = %+v", r2)

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), failStage: "meetingApartments"}
	svc, _ = service(store, true)
	r22 := svc.ListMeetingApartments(ctx, "v1", "")
	assert.False(t, r22.OK, "picker list failure = %+v", r22)
	assert.Equal(t, sharedusecase.CodeFailed, r22.Code, "picker list failure = %+v", r22)
}

func TestRequestConfirmationFailureStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	answers := voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}}
	newSvc := func(store *fakeStore) *usecase.Service {
		svc, _ := service(store, true)
		return svc
	}

	// The account lookup behind the open-voting resolution fails.
	store := &fakeStore{tenant: openVoting(true), votable: votable()}
	svc := newSvc(store)
	svc.Accounts = fakeAccounts{approved: true, err: errStoreBoom}
	r := svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, r.OK, "access failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "access failure = %+v", r)

	store = &fakeStore{tenantErr: errStoreBoom}
	svc = newSvc(store)
	r = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, r.OK, "tenant lookup = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "tenant lookup = %+v", r)

	store = &fakeStore{tenant: openVoting(true), votableErr: errStoreBoom}
	svc = newSvc(store)
	r = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, r.OK, "votable = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "votable = %+v", r)

	store = &fakeStore{tenant: openVoting(true), votable: votable(), recentErr: errStoreBoom}
	svc = newSvc(store)
	r = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, r.OK, "recent = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "recent = %+v", r)

	store = &fakeStore{tenant: openVoting(true), votable: votable()}
	svc = newSvc(store)
	svc.Accounts = fakeAccounts{approved: true, contactErr: errStoreBoom}
	r = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, r.OK, "contact = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "contact = %+v", r)

	// A gone account has no contact to mail.
	store = &fakeStore{tenant: openVoting(true), votable: votable()}
	svc = newSvc(store)
	svc.Accounts = fakeAccounts{approved: true, contactNil: true}
	r = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, r.OK, "gone contact = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "gone contact = %+v", r)

	store = &fakeStore{tenant: openVoting(true), votable: votable(), saveErr: errStoreBoom}
	svc = newSvc(store)
	r = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, r.OK, "save = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "save = %+v", r)

	// A failed cleanup after a failed email is logged, not fatal.
	store = &fakeStore{tenant: openVoting(true), votable: votable(), deleteErr: errStoreBoom}
	svc, mailer := service(store, true)
	mailer.fail = true
	r = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, r.OK, "mail+delete failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "mail+delete failure = %+v", r)
}

func TestTenantDetailFailureStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store := &fakeStore{tenantErr: errStoreBoom}
	svc, _ := service(store, true)
	r := svc.TenantDetail(ctx, "u", "v1", now)
	assert.False(t, r.OK, "tenant lookup = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "tenant lookup = %+v", r)

	store = &fakeStore{tenant: openVoting(true), ownedErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.TenantDetail(ctx, "u", "v1", now)
	assert.False(t, r.OK, "owned count = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "owned count = %+v", r)

	store = &fakeStore{tenant: openVoting(true), ownedCount: 2, votable: votable(), ownBallotsErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.TenantDetail(ctx, "u", "v1", now)
	assert.False(t, r.OK, "own ballots = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "own ballots = %+v", r)

	// With every apartment still waiting, own ballots are not read at all.
	store = &fakeStore{tenant: openVoting(true), ownedCount: 1, votable: votable(), ownBallotsErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.TenantDetail(ctx, "u", "v1", now)
	assert.True(t, r.OK, "all waiting = %+v, want ok without reading ballots", r)
}

func TestCreateVotingStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	raw := voting.InputRequest{
		HoaID: "h1", Title: "Budżet",
		Questions: []voting.QuestionInput{{Text: "Czy budżet?"}},
	}

	store := &fakeStore{hoaErr: errStoreBoom}
	svc, _ := service(store, true)
	r := svc.CreateVoting(ctx, raw, now)
	assert.False(t, r.OK, "hoa lookup = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "hoa lookup = %+v", r)

	store = &fakeStore{hoaMissing: true}
	svc, _ = service(store, true)
	r = svc.CreateVoting(ctx, raw, now)
	assert.False(t, r.OK, "unknown hoa = %+v", r)
	assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "unknown hoa = %+v", r)

	store = &fakeStore{createErr: errStoreBoom}
	svc, _ = service(store, true)
	r = svc.CreateVoting(ctx, raw, now)
	assert.False(t, r.OK, "create failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "create failure = %+v", r)

	store = &fakeStore{}
	svc, _ = service(store, true)
	r = svc.CreateVoting(ctx, raw, now)
	assert.True(t, r.OK, "created = %+v", r)
	assert.Equal(t, "v1", r.Data.ID, "created = %+v", r)
	r = svc.CreateVoting(ctx, voting.InputRequest{}, now)
	assert.False(t, r.OK, "empty input = %+v, want invalid", r)
}
