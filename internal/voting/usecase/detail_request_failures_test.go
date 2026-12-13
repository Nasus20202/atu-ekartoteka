package usecase_test

import (
	"context"
	"encoding/json"
	"testing"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"
)

func TestAdminDetailFailureStages(t *testing.T) {
	ctx := context.Background()
	for _, stage := range []string{"counts", "shares", "hoaShares", "ballots", "eligible", "hoaApartments", "meetingApartments"} {
		store := &fakeStore{voting: adminVoting(voting.StatusDraft, nil), failStage: stage}
		svc, _ := service(store, true)
		if r := svc.AdminDetail(ctx, "v1"); r.OK || r.Code != sharedusecase.CodeFailed {
			t.Errorf("stage %s: %+v, want failed", stage, r)
		}
	}

	store := &fakeStore{findErr: errStoreBoom}
	svc, _ := service(store, true)
	if r := svc.AdminDetail(ctx, "v1"); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("find failure = %+v", r)
	}
	if r := svc.ListMeetingApartments(ctx, "v1", ""); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("picker find failure = %+v", r)
	}

	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), failStage: "meetingApartments"}
	svc, _ = service(store, true)
	if r := svc.ListMeetingApartments(ctx, "v1", ""); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("picker list failure = %+v", r)
	}
}

func TestRequestConfirmationFailureStages(t *testing.T) {
	ctx := context.Background()
	answers := json.RawMessage(`{"a1":{"q1":"FOR"}}`)
	newSvc := func(store *fakeStore) *usecase.Service {
		svc, _ := service(store, true)
		return svc
	}

	// The account lookup behind the open-voting resolution fails.
	store := &fakeStore{tenant: openVoting(true), votable: votable()}
	svc := newSvc(store)
	svc.Accounts = fakeAccounts{approved: true, err: errStoreBoom}
	if r := svc.RequestConfirmation(ctx, "u", "v1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("access failure = %+v", r)
	}

	store = &fakeStore{tenantErr: errStoreBoom}
	svc = newSvc(store)
	if r := svc.RequestConfirmation(ctx, "u", "v1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("tenant lookup = %+v", r)
	}

	store = &fakeStore{tenant: openVoting(true), votableErr: errStoreBoom}
	svc = newSvc(store)
	if r := svc.RequestConfirmation(ctx, "u", "v1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("votable = %+v", r)
	}

	store = &fakeStore{tenant: openVoting(true), votable: votable(), recentErr: errStoreBoom}
	svc = newSvc(store)
	if r := svc.RequestConfirmation(ctx, "u", "v1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("recent = %+v", r)
	}

	store = &fakeStore{tenant: openVoting(true), votable: votable()}
	svc = newSvc(store)
	svc.Accounts = fakeAccounts{approved: true, contactErr: errStoreBoom}
	if r := svc.RequestConfirmation(ctx, "u", "v1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("contact = %+v", r)
	}

	// A gone account has no contact to mail.
	store = &fakeStore{tenant: openVoting(true), votable: votable()}
	svc = newSvc(store)
	svc.Accounts = fakeAccounts{approved: true, contactNil: true}
	if r := svc.RequestConfirmation(ctx, "u", "v1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("gone contact = %+v", r)
	}

	store = &fakeStore{tenant: openVoting(true), votable: votable(), saveErr: errStoreBoom}
	svc = newSvc(store)
	if r := svc.RequestConfirmation(ctx, "u", "v1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("save = %+v", r)
	}

	// A failed cleanup after a failed email is logged, not fatal.
	store = &fakeStore{tenant: openVoting(true), votable: votable(), deleteErr: errStoreBoom}
	svc, mailer := service(store, true)
	mailer.fail = true
	if r := svc.RequestConfirmation(ctx, "u", "v1", answers, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("mail+delete failure = %+v", r)
	}
}

func TestTenantDetailFailureStages(t *testing.T) {
	ctx := context.Background()

	store := &fakeStore{tenantErr: errStoreBoom}
	svc, _ := service(store, true)
	if r := svc.TenantDetail(ctx, "u", "v1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("tenant lookup = %+v", r)
	}

	store = &fakeStore{tenant: openVoting(true), ownedErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.TenantDetail(ctx, "u", "v1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("owned count = %+v", r)
	}

	store = &fakeStore{tenant: openVoting(true), ownedCount: 2, votable: votable(), ownBallotsErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.TenantDetail(ctx, "u", "v1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("own ballots = %+v", r)
	}

	// With every apartment still waiting, own ballots are not read at all.
	store = &fakeStore{tenant: openVoting(true), ownedCount: 1, votable: votable(), ownBallotsErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.TenantDetail(ctx, "u", "v1", now); !r.OK {
		t.Errorf("all waiting = %+v, want ok without reading ballots", r)
	}
}

func TestCreateVotingStageFailures(t *testing.T) {
	ctx := context.Background()
	raw := map[string]any{
		"hoaId": "h1", "title": "Budżet",
		"questions": []any{map[string]any{"text": "Czy budżet?"}},
	}

	store := &fakeStore{hoaErr: errStoreBoom}
	svc, _ := service(store, true)
	if r := svc.CreateVoting(ctx, raw, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("hoa lookup = %+v", r)
	}

	store = &fakeStore{hoaMissing: true}
	svc, _ = service(store, true)
	if r := svc.CreateVoting(ctx, raw, now); r.OK || r.Code != sharedusecase.CodeInvalid {
		t.Errorf("unknown hoa = %+v", r)
	}

	store = &fakeStore{createErr: errStoreBoom}
	svc, _ = service(store, true)
	if r := svc.CreateVoting(ctx, raw, now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("create failure = %+v", r)
	}

	store = &fakeStore{}
	svc, _ = service(store, true)
	if r := svc.CreateVoting(ctx, raw, now); !r.OK || r.Data.ID != "v1" {
		t.Errorf("created = %+v", r)
	}
	if r := svc.CreateVoting(ctx, map[string]any{}, now); r.OK {
		t.Errorf("empty input = %+v, want invalid", r)
	}
}
