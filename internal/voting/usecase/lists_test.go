package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"
)

var errStoreBoom = errors.New("store boom")

func tenantSource(id string, status voting.Status) voting.TenantSource {
	return voting.TenantSource{
		ID: id, Title: "Ważne", Status: status, HoaName: "Wspólnota",
		ApartmentCount: 2, QuestionCount: 1, BallotCount: 1,
	}
}

func TestTenantVotingsList(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{tenantList: []voting.TenantSource{
		tenantSource("v1", voting.StatusActive),
		tenantSource("v2", voting.StatusClosed),
	}}
	svc, _ := service(store, true)

	result := svc.TenantVotings(ctx, "u1", []voting.Status{voting.StatusActive, voting.StatusClosed}, now)
	if !result.OK || len(result.Data) != 2 || result.Data[0].ID != "v1" {
		t.Errorf("approved list = %+v", result)
	}

	pending, _ := service(store, false)
	if denied := pending.TenantVotings(ctx, "u1", nil, now); denied.OK || denied.Code != usecase.CodeForbidden {
		t.Errorf("pending = %+v", denied)
	}

	store.storeErr = errStoreBoom
	if failed := svc.TenantVotings(ctx, "u1", nil, now); failed.OK || failed.Code != sharedusecase.CodeFailed {
		t.Errorf("store error = %+v", failed)
	}
}

func TestDashboardVotingsAsksForActiveOnly(t *testing.T) {
	store := &fakeStore{tenantList: []voting.TenantSource{tenantSource("v1", voting.StatusActive)}}
	svc, _ := service(store, true)

	result := svc.DashboardVotings(context.Background(), "u1", now)
	if !result.OK || len(result.Data) != 1 {
		t.Fatalf("dashboard votings = %+v", result)
	}
	if len(store.lastStatuses) != 1 || store.lastStatuses[0] != voting.StatusActive {
		t.Errorf("statuses asked = %v", store.lastStatuses)
	}
}

func TestTenantDetail(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{
		tenant:     openVoting(true),
		votable:    votable(),
		ownedCount: 2,
		ownBallots: []voting.OwnBallotSource{{
			ID: "b1",
			Apartment: labels.Apartment{
				Address: strptr("Lipowa"), Building: strptr("1"), Number: "2",
			},
			Votes: []voting.Vote{{QuestionID: "q1", Choice: voting.ChoiceFor}},
		}},
	}
	svc, _ := service(store, true)

	detail := svc.TenantDetail(ctx, "u1", "v1", now)
	if !detail.OK {
		t.Fatalf("detail = %+v", detail.Data)
	}
	if detail.Data.OwnedApartmentCount != 2 || len(detail.Data.WaitingApartments) != 1 || len(detail.Data.OwnBallots) != 1 {
		t.Errorf("detail = %+v", detail.Data)
	}
	if !detail.Data.Open {
		t.Error("active voting without deadline must be open")
	}

	pending, _ := service(store, false)
	if denied := pending.TenantDetail(ctx, "u1", "v1", now); denied.OK || denied.Code != usecase.CodeForbidden {
		t.Errorf("pending detail = %+v", denied)
	}

	store.tenant = nil
	if missing := svc.TenantDetail(ctx, "u1", "v1", now); missing.OK || missing.Code != sharedusecase.CodeNotFound {
		t.Errorf("missing detail = %+v", missing)
	}
}

func TestCountAwaiting(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{awaiting: 3}
	svc, _ := service(store, true)

	count, approved, err := svc.CountAwaiting(ctx, "u1", now)
	if err != nil || !approved || count != 3 {
		t.Errorf("approved count = %d %v %v", count, approved, err)
	}

	pending, _ := service(store, false)
	count, approved, err = pending.CountAwaiting(ctx, "u1", now)
	if err != nil || approved || count != 0 {
		t.Errorf("pending count = %d %v %v", count, approved, err)
	}
}

func TestAdminListAndDetail(t *testing.T) {
	ctx := context.Background()
	endsAt := now
	store := &fakeStore{
		voting: &votingstore.AdminVoting{
			Source: voting.Source{
				ID: "v1", Title: "Ważne", Status: voting.StatusActive, EndsAt: &endsAt, AllowAbstain: true,
				Hoa:       voting.HoaRef{ID: "h1", Name: "Wspólnota"},
				Questions: []voting.QuestionDto{{ID: "q1", Text: "Pytanie"}},
			},
			BallotCount: 1,
		},
		adminList: []voting.ListItemSource{
			{ID: "v1", Title: "Ważne", Status: voting.StatusActive, Hoa: voting.HoaRef{ID: "h1", Name: "Wspólnota"}},
		},
		statusCounts:  voting.StatusCountsDto{Active: 1},
		countRows:     []voting.VoteCountRow{{QuestionID: "q1", Choice: voting.ChoiceFor, Count: 1}},
		shareRows:     []voting.ShareRow{{QuestionID: "q1", Choice: voting.ChoiceFor, Share: 0.5}},
		participating: 0.5,
		hoaShares:     votingstore.HoaShares{Total: 1, WithoutShare: 0},
		hoaApartments: 2,
		meeting: []voting.OwnedApartment{{
			ID: "a1",
			Apartment: labels.Apartment{
				Address: strptr("Lipowa"), Building: strptr("1"), Number: "2",
			},
		}},
	}
	svc, _ := service(store, true)

	list := svc.AdminList(ctx, voting.AllVotings)
	if !list.OK || len(list.Data.Votings) != 1 || list.Data.CountsByStatus.Active != 1 {
		t.Errorf("admin list = %+v", list)
	}

	detail := svc.AdminDetail(ctx, "v1")
	if !detail.OK || detail.Data.BallotCount != 1 || len(detail.Data.Results) != 1 || len(detail.Data.MeetingApartments) != 1 {
		t.Errorf("admin detail = %+v", detail.Data)
	}

	meeting := svc.ListMeetingApartments(ctx, "v1", "")
	if !meeting.OK || len(meeting.Data) != 1 {
		t.Errorf("meeting apartments = %+v", meeting)
	}

	empty := &fakeStore{}
	svcEmpty, _ := service(empty, true)
	if missing := svcEmpty.AdminDetail(ctx, "v1"); missing.OK || missing.Code != sharedusecase.CodeNotFound {
		t.Errorf("missing detail = %+v", missing)
	}
	if missing := svcEmpty.ListMeetingApartments(ctx, "v1", ""); missing.OK || missing.Code != sharedusecase.CodeNotFound {
		t.Errorf("missing meeting = %+v", missing)
	}

	store.storeErr = errStoreBoom
	if failed := svc.AdminList(ctx, voting.AllVotings); failed.OK || failed.Code != sharedusecase.CodeFailed {
		t.Errorf("list store error = %+v", failed)
	}
	if failed := svc.AdminDetail(ctx, "v1"); failed.OK || failed.Code != sharedusecase.CodeFailed {
		t.Errorf("detail store error = %+v", failed)
	}
	store.storeErr = nil
	store.countsErr = errStoreBoom
	if failed := svc.AdminList(ctx, voting.AllVotings); failed.OK || failed.Code != sharedusecase.CodeFailed {
		t.Errorf("counts store error = %+v", failed)
	}
}

func TestNotifyVoters(t *testing.T) {
	ctx := context.Background()
	open := &fakeStore{
		voting: adminVoting(voting.StatusActive, nil),
		recipients: []votingstore.Recipient{
			{ID: "u1", Name: strptr("Anna"), Email: "anna@example.com"},
			{ID: "u2", Email: "bartek@example.com"},
			{ID: "u3", Email: "celina@example.com"},
		},
	}
	svc, mailer := service(open, true)

	if refused := svc.NotifyVoters(ctx, "v1", nil, now); refused.OK {
		t.Error("no recipients must be refused")
	}
	if refused := svc.NotifyVoters(ctx, "v1", make([]string, 501), now); refused.OK {
		t.Error("over the recipient limit must be refused")
	}

	result := svc.NotifyVoters(ctx, "v1", []string{"u2", "u1", "u2", "ghost"}, now)
	if !result.OK || result.Data.Sent != 2 || result.Data.Failed != 0 {
		t.Errorf("notify = %+v", result)
	}
	if mailer.sent != 2 {
		t.Errorf("mailer sent = %d", mailer.sent)
	}

	closed := &fakeStore{voting: adminVoting(voting.StatusClosed, nil)}
	svcClosed, _ := service(closed, true)
	if refused := svcClosed.NotifyVoters(ctx, "v1", []string{"u1"}, now); refused.OK {
		t.Error("closed voting must refuse notification")
	}

	missing, _ := service(&fakeStore{}, true)
	if denied := missing.NotifyVoters(ctx, "v1", []string{"u1"}, now); denied.OK || denied.Code != sharedusecase.CodeNotFound {
		t.Errorf("missing voting notify = %+v", denied)
	}

	failing := &fakeStore{
		voting:     adminVoting(voting.StatusActive, nil),
		recipients: []votingstore.Recipient{{ID: "u1", Email: "anna@example.com"}},
	}
	svcFail, mailerFail := service(failing, true)
	mailerFail.fail = true
	failedResult := svcFail.NotifyVoters(ctx, "v1", []string{"u1"}, now)
	if !failedResult.OK || failedResult.Data.Sent != 0 || failedResult.Data.Failed != 1 {
		t.Errorf("failing mailer = %+v", failedResult)
	}
}
