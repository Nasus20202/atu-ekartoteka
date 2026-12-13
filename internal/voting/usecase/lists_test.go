package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	t.Parallel()
	ctx := context.Background()
	store := &fakeStore{tenantList: []voting.TenantSource{
		tenantSource("v1", voting.StatusActive),
		tenantSource("v2", voting.StatusClosed),
	}}
	svc, _ := service(store, true)

	result := svc.TenantVotings(ctx, "u1", []voting.Status{voting.StatusActive, voting.StatusClosed}, now)
	assert.True(t, result.OK, "approved list = %+v", result)
	assert.Equal(t, 2, len(result.Data), "approved list = %+v", result)
	assert.Equal(t, "v1", result.Data[0].ID, "approved list = %+v", result)

	pending, _ := service(store, false)
	denied := pending.TenantVotings(ctx, "u1", nil, now)
	assert.False(t, denied.OK, "pending = %+v", denied)
	assert.Equal(t, usecase.CodeForbidden, denied.Code, "pending = %+v", denied)

	store.storeErr = errStoreBoom
	failed := svc.TenantVotings(ctx, "u1", nil, now)
	assert.False(t, failed.OK, "store error = %+v", failed)
	assert.Equal(t, sharedusecase.CodeFailed, failed.Code, "store error = %+v", failed)
}

func TestDashboardVotingsAsksForActiveOnly(t *testing.T) {
	t.Parallel()
	store := &fakeStore{tenantList: []voting.TenantSource{tenantSource("v1", voting.StatusActive)}}
	svc, _ := service(store, true)

	result := svc.DashboardVotings(context.Background(), "u1", now)
	require.True(t, result.OK, "dashboard votings = %+v", result)
	require.Equal(t, 1, len(result.Data), "dashboard votings = %+v", result)
	assert.Equal(t, 1, len(store.lastStatuses), "statuses asked = %v", store.lastStatuses)
	assert.Equal(t, voting.StatusActive, store.lastStatuses[0], "statuses asked = %v", store.lastStatuses)
}

func TestTenantDetail(t *testing.T) {
	t.Parallel()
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
	require.True(t, detail.OK, "detail = %+v", detail.Data)
	assert.Equal(t, 2, detail.Data.OwnedApartmentCount, "detail = %+v", detail.Data)
	assert.Equal(t, 1, len(detail.Data.WaitingApartments), "detail = %+v", detail.Data)
	assert.Equal(t, 1, len(detail.Data.OwnBallots), "detail = %+v", detail.Data)
	assert.True(t, detail.Data.Open, "active voting without deadline must be open")

	pending, _ := service(store, false)
	denied := pending.TenantDetail(ctx, "u1", "v1", now)
	assert.False(t, denied.OK, "pending detail = %+v", denied)
	assert.Equal(t, usecase.CodeForbidden, denied.Code, "pending detail = %+v", denied)

	store.tenant = nil
	missing := svc.TenantDetail(ctx, "u1", "v1", now)
	assert.False(t, missing.OK, "missing detail = %+v", missing)
	assert.Equal(t, sharedusecase.CodeNotFound, missing.Code, "missing detail = %+v", missing)
}

func TestCountAwaiting(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &fakeStore{awaiting: 3}
	svc, _ := service(store, true)

	count, approved, err := svc.CountAwaiting(ctx, "u1", now)
	assert.NoError(t, err, "approved count = %d %v %v", count, approved, err)
	assert.True(t, approved, "approved count = %d %v %v", count, approved, err)
	assert.Equal(t, 3, count, "approved count = %d %v %v", count, approved, err)

	pending, _ := service(store, false)
	count, approved, err = pending.CountAwaiting(ctx, "u1", now)
	assert.NoError(t, err, "pending count = %d %v %v", count, approved, err)
	assert.False(t, approved, "pending count = %d %v %v", count, approved, err)
	assert.Equal(t, 0, count, "pending count = %d %v %v", count, approved, err)
}

func TestAdminListAndDetail(t *testing.T) {
	t.Parallel()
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
	assert.True(t, list.OK, "admin list = %+v", list)
	assert.Equal(t, 1, len(list.Data.Votings), "admin list = %+v", list)
	assert.Equal(t, 1, list.Data.CountsByStatus.Active, "admin list = %+v", list)

	detail := svc.AdminDetail(ctx, "v1")
	assert.True(t, detail.OK, "admin detail = %+v", detail.Data)
	assert.Equal(t, 1, detail.Data.BallotCount, "admin detail = %+v", detail.Data)
	assert.Equal(t, 1, len(detail.Data.Results), "admin detail = %+v", detail.Data)
	assert.Equal(t, 1, len(detail.Data.MeetingApartments), "admin detail = %+v", detail.Data)

	meeting := svc.ListMeetingApartments(ctx, "v1", "")
	assert.True(t, meeting.OK, "meeting apartments = %+v", meeting)
	assert.Equal(t, 1, len(meeting.Data), "meeting apartments = %+v", meeting)

	empty := &fakeStore{}
	svcEmpty, _ := service(empty, true)
	missing := svcEmpty.AdminDetail(ctx, "v1")
	assert.False(t, missing.OK, "missing detail = %+v", missing)
	assert.Equal(t, sharedusecase.CodeNotFound, missing.Code, "missing detail = %+v", missing)
	missing2 := svcEmpty.ListMeetingApartments(ctx, "v1", "")
	assert.False(t, missing2.OK, "missing2 meeting = %+v", missing2)
	assert.Equal(t, sharedusecase.CodeNotFound, missing2.Code, "missing2 meeting = %+v", missing2)

	store.storeErr = errStoreBoom
	failed := svc.AdminList(ctx, voting.AllVotings)
	assert.False(t, failed.OK, "list store error = %+v", failed)
	assert.Equal(t, sharedusecase.CodeFailed, failed.Code, "list store error = %+v", failed)
	failed2 := svc.AdminDetail(ctx, "v1")
	assert.False(t, failed2.OK, "detail store error = %+v", failed2)
	assert.Equal(t, sharedusecase.CodeFailed, failed2.Code, "detail store error = %+v", failed2)
	store.storeErr = nil
	store.countsErr = errStoreBoom
	failed = svc.AdminList(ctx, voting.AllVotings)
	assert.False(t, failed.OK, "counts store error = %+v", failed)
	assert.Equal(t, sharedusecase.CodeFailed, failed.Code, "counts store error = %+v", failed)
}

func TestNotifyVoters(t *testing.T) {
	t.Parallel()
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

	refused := svc.NotifyVoters(ctx, "v1", nil, now)
	assert.False(t, refused.OK, "no recipients must be refused")
	refused = svc.NotifyVoters(ctx, "v1", make([]string, 501), now)
	assert.False(t, refused.OK, "over the recipient limit must be refused")

	result := svc.NotifyVoters(ctx, "v1", []string{"u2", "u1", "u2", "ghost"}, now)
	assert.True(t, result.OK, "notify = %+v", result)
	assert.Equal(t, 2, result.Data.Sent, "notify = %+v", result)
	assert.Equal(t, 0, result.Data.Failed, "notify = %+v", result)
	assert.Equal(t, 2, mailer.sent, "mailer sent = %d", mailer.sent)

	closed := &fakeStore{voting: adminVoting(voting.StatusClosed, nil)}
	svcClosed, _ := service(closed, true)
	refused = svcClosed.NotifyVoters(ctx, "v1", []string{"u1"}, now)
	assert.False(t, refused.OK, "closed voting must refuse notification")

	missing, _ := service(&fakeStore{}, true)
	denied := missing.NotifyVoters(ctx, "v1", []string{"u1"}, now)
	assert.False(t, denied.OK, "missing voting notify = %+v", denied)
	assert.Equal(t, sharedusecase.CodeNotFound, denied.Code, "missing voting notify = %+v", denied)

	failing := &fakeStore{
		voting:     adminVoting(voting.StatusActive, nil),
		recipients: []votingstore.Recipient{{ID: "u1", Email: "anna@example.com"}},
	}
	svcFail, mailerFail := service(failing, true)
	mailerFail.fail = true
	failedResult := svcFail.NotifyVoters(ctx, "v1", []string{"u1"}, now)
	assert.True(t, failedResult.OK, "failing mailer = %+v", failedResult)
	assert.Equal(t, 0, failedResult.Data.Sent, "failing mailer = %+v", failedResult)
	assert.Equal(t, 1, failedResult.Data.Failed, "failing mailer = %+v", failedResult)
}
