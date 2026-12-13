package usecase_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"
)

var now = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

func strptr(value string) *string { return &value }

// fakeStore implements the voting store through the embedded interface; only
// the methods a test sets up answer, the rest would panic.
type fakeStore struct {
	usecase.Votings

	tenantList    []voting.TenantSource
	adminList     []voting.ListItemSource
	statusCounts  voting.StatusCountsDto
	countRows     []voting.VoteCountRow
	shareRows     []voting.ShareRow
	participating float64
	hoaShares     votingstore.HoaShares
	ballotsList   []voting.VoterSource
	eligible      []voting.EligibleVoterSource
	hoaApartments int
	meeting       []voting.OwnedApartment
	recipients    []votingstore.Recipient
	awaiting      int
	ownedCount    int
	ownBallots    []voting.OwnBallotSource
	storeErr      error
	countsErr     error
	lastStatuses  []voting.Status

	voting           *votingstore.AdminVoting
	tenant           *voting.Source
	votable          []votingstore.VoterApartmentInfo
	recent           *time.Time
	pending          *votingstore.Confirmation
	saved            voting.BallotAnswers
	deleted          []string
	castCount        int
	castCalls        int
	castErr          error
	castOutcome      votingstore.CastResult
	pendingErr       error
	ownedErr         error
	deleteErr        error
	changeOK         bool
	findErr          error
	hoaErr           error
	updateErr        error
	changeErr        error
	deleteDraftErr   error
	meetingOutcome   votingstore.AddMeetingBallotResult
	meetingErr       error
	meetingDeleteOK  bool
	meetingDeleteSet bool
	meetingDeleteErr error
	deleteOK         bool
	updateOut        votingstore.UpdateDraftOutcome
	failStage        string
	tenantErr        error
	ownBallotsErr    error
	votableErr       error
	recentErr        error
	saveErr          error
	createErr        error
	hoaMissing       bool
}

func (f *fakeStore) FindVotingByID(_ context.Context, _ string) (*votingstore.AdminVoting, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	return f.voting, nil
}

func (f *fakeStore) FindTenantVoting(_ context.Context, _, _ string) (*voting.Source, error) {
	return f.tenant, f.tenantErr
}

func (f *fakeStore) ListVotableApartments(_ context.Context, _, _, _ string) ([]votingstore.VoterApartmentInfo, error) {
	return f.votable, f.votableErr
}

func (f *fakeStore) ListOwnedApartmentsByIDs(_ context.Context, _, _ string, ids []string) ([]votingstore.VoterApartmentInfo, error) {
	if f.ownedErr != nil {
		return nil, f.ownedErr
	}
	list := []votingstore.VoterApartmentInfo{}
	for _, info := range f.votable {
		for _, id := range ids {
			if info.ID == id {
				list = append(list, info)
			}
		}
	}
	return list, nil
}

func (f *fakeStore) FindRecentConfirmation(_ context.Context, _ string, _ time.Time) (*time.Time, error) {
	return f.recent, f.recentErr
}

func (f *fakeStore) SaveConfirmation(_ context.Context, _, _, _ string, answers voting.BallotAnswers, _ time.Time) (string, error) {
	f.saved = answers
	if f.saveErr != nil {
		return "", f.saveErr
	}
	return "confirmation-1", nil
}

func (f *fakeStore) FindConfirmationByTokenHash(_ context.Context, _ string) (*votingstore.Confirmation, error) {
	if f.pendingErr != nil {
		return nil, f.pendingErr
	}
	return f.pending, nil
}

func (f *fakeStore) DeleteConfirmation(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return f.deleteErr
}

func (f *fakeStore) CastBallots(_ context.Context, _, _, _, _ string, _ voting.BallotAnswers, _ time.Time) (int, votingstore.CastResult, error) {
	f.castCalls++
	if f.castErr != nil {
		return 0, "", f.castErr
	}
	if f.castOutcome != "" {
		return f.castCount, f.castOutcome, nil
	}
	if f.castCount == 0 {
		return 0, votingstore.CastNothingToVote, nil
	}
	// Single-use: after a successful cast the pending row is gone.
	f.pending = nil
	return f.castCount, votingstore.CastOK, nil
}

func (f *fakeStore) HoaExists(_ context.Context, _ string) (bool, error) {
	if f.hoaErr != nil {
		return false, f.hoaErr
	}
	return !f.hoaMissing, nil
}

func (f *fakeStore) UpdateDraftVoting(_ context.Context, _ string, _ voting.Input, _ time.Time) (votingstore.UpdateDraftOutcome, error) {
	if f.updateErr != nil {
		return "", f.updateErr
	}
	if f.updateOut == "" {
		return votingstore.UpdateUpdated, nil
	}
	return f.updateOut, nil
}

func (f *fakeStore) ChangeVotingStatus(_ context.Context, _ string, _, _ voting.Status, _ time.Time) (bool, error) {
	if f.changeErr != nil {
		return false, f.changeErr
	}
	return f.changeOK, nil
}

func (f *fakeStore) DeleteDraftVoting(_ context.Context, _ string) (bool, error) {
	if f.deleteDraftErr != nil {
		return false, f.deleteDraftErr
	}
	return f.deleteOK, nil
}

func (f *fakeStore) CreateVoting(_ context.Context, _ voting.Input, _ time.Time) (string, error) {
	if f.createErr != nil {
		return "", f.createErr
	}
	return "v1", nil
}

func (f *fakeStore) AddMeetingBallot(_ context.Context, _, _, _ string, _ voting.Answers, _, _ time.Time) (string, votingstore.AddMeetingBallotResult, error) {
	if f.meetingErr != nil {
		return "", "", f.meetingErr
	}
	if f.meetingOutcome != "" {
		return "b1", f.meetingOutcome, nil
	}
	return "b1", votingstore.MeetingAdded, nil
}

func (f *fakeStore) DeleteMeetingBallot(_ context.Context, _, _ string) (bool, error) {
	if f.meetingDeleteErr != nil {
		return false, f.meetingDeleteErr
	}
	if f.meetingDeleteSet {
		return f.meetingDeleteOK, nil
	}
	return true, nil
}

type fakeAccounts struct {
	approved   bool
	gone       bool
	err        error
	contactErr error
	contactNil bool
}

func (a fakeAccounts) FindAccess(_ context.Context, _ string) (*auth.Access, error) {
	if a.err != nil {
		return nil, a.err
	}
	if a.gone {
		return nil, nil
	}
	status := auth.StatusPending
	if a.approved {
		status = auth.StatusApproved
	}
	return &auth.Access{Role: auth.RoleTenant, Status: status}, nil
}

func (a fakeAccounts) FindContact(_ context.Context, _ string) (*voting.AccountContact, error) {
	if a.contactNil {
		return nil, nil
	}
	if a.contactErr != nil {
		return nil, a.contactErr
	}
	if a.gone {
		return nil, nil
	}
	return &voting.AccountContact{Email: "owner@example.com", Name: strptr("Owner")}, nil
}

type fakeMailer struct {
	fail bool
	sent int
}

func (m *fakeMailer) SendVoteConfirmation(_ context.Context, _, _, _ string, _ []email.BallotSummary, _ int, _ string) email.Result {
	m.sent++
	if m.fail {
		return email.Result{OK: false}
	}
	return email.Result{OK: true, Delivery: email.DeliverySent}
}

func (m *fakeMailer) SendVotingNotification(_ context.Context, _, _, _, _, _, _ string) email.Result {
	m.sent++
	if m.fail {
		return email.Result{OK: false}
	}
	return email.Result{OK: true, Delivery: email.DeliverySent}
}

func adminVoting(status voting.Status, endsAt *time.Time) *votingstore.AdminVoting {
	return &votingstore.AdminVoting{
		Source: voting.Source{
			ID: "v1", Title: "Ważne", Status: status, EndsAt: endsAt, AllowAbstain: true,
			Hoa:       voting.HoaRef{ID: "h1", Name: "Wspólnota"},
			Questions: []voting.QuestionDto{{ID: "q1", Text: "Pytanie"}},
		},
		UpdatedAt: now,
	}
}

func openVoting(allowAbstain bool) *voting.Source {
	return &voting.Source{
		ID: "v1", Title: "Ważne", Status: voting.StatusActive, AllowAbstain: allowAbstain,
		Hoa:       voting.HoaRef{ID: "h1", Name: "Wspólnota"},
		Questions: []voting.QuestionDto{{ID: "q1", Text: "Pytanie"}},
	}
}

func votable() []votingstore.VoterApartmentInfo {
	return []votingstore.VoterApartmentInfo{{
		ID: "a1",
		Apartment: labels.Apartment{
			Address: strptr("Lipowa"), Building: strptr("1"), Number: "2",
		},
	}}
}

func service(store *fakeStore, approved bool) (*usecase.Service, *fakeMailer) {
	mailer := &fakeMailer{}
	return &usecase.Service{
		Votings:  store,
		Accounts: fakeAccounts{approved: approved},
		Mail:     mailer,
	}, mailer
}

func TestChangeStatusTransitions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	past := now.Add(-time.Hour)

	// An invalid transition is refused and nothing changes.
	store := &fakeStore{voting: adminVoting(voting.StatusArchived, nil)}
	svc, _ := service(store, true)
	result := svc.ChangeStatus(ctx, "v1", "ACTIVE", now)
	assert.False(t, result.OK, "archived->active = %+v, want invalid", result)
	assert.Equal(t, sharedusecase.CodeInvalid, result.Code, "archived->active = %+v, want invalid", result)
	// An unknown status is invalid data.
	result = svc.ChangeStatus(ctx, "v1", "OPEN", now)
	assert.False(t, result.OK, "unknown status = %+v, want invalid", result)
	assert.Equal(t, sharedusecase.CodeInvalid, result.Code, "unknown status = %+v, want invalid", result)
	// A draft whose deadline passed cannot be published.
	store = &fakeStore{voting: adminVoting(voting.StatusDraft, &past)}
	svc, _ = service(store, true)
	result = svc.ChangeStatus(ctx, "v1", "ACTIVE", now)
	assert.False(t, result.OK, "expired activation = %+v", result)
	assert.Equal(t, "The voting deadline has already passed", result.Message, "expired activation = %+v", result)
	// A valid transition goes through the store.
	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), changeOK: true}
	svc, _ = service(store, true)
	result = svc.ChangeStatus(ctx, "v1", "ACTIVE", now)
	assert.True(t, result.OK, "activation = %+v, want ok ACTIVE", result)
	assert.Equal(t, voting.StatusActive, result.Data.Status, "activation = %+v, want ok ACTIVE", result)
	// A lost race is a conflict.
	store.changeOK = false
	result = svc.ChangeStatus(ctx, "v1", "ACTIVE", now)
	assert.False(t, result.OK, "conflict = %+v, want invalid", result)
	assert.Equal(t, sharedusecase.CodeInvalid, result.Code, "conflict = %+v, want invalid", result)
	// A missing voting is not found.
	store = &fakeStore{}
	svc, _ = service(store, true)
	result = svc.ChangeStatus(ctx, "v1", "ACTIVE", now)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "missing = %+v, want not-found", result)
}

func TestDeleteAndUpdateGuards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// Only a draft can be deleted or edited.
	store := &fakeStore{voting: adminVoting(voting.StatusActive, nil)}
	svc, _ := service(store, true)
	result := svc.DeleteVoting(ctx, "v1")
	assert.False(t, result.OK, "deleting an active voting must be refused")
	raw := map[string]any{
		"hoaId": "h1", "title": "Tytuł",
		"questions": []any{map[string]any{"text": "Pytanie"}},
	}
	result = svc.UpdateVoting(ctx, "v1", raw, now)
	assert.False(t, result.OK, "editing an active voting must be refused")
	// A draft with meeting ballots is locked against question changes.
	store = &fakeStore{voting: adminVoting(voting.StatusDraft, nil), updateOut: votingstore.UpdateLocked}
	svc, _ = service(store, true)
	result = svc.UpdateVoting(ctx, "v1", raw, now)
	assert.False(t, result.OK, "locked update = %+v, want invalid with a message", result)
	assert.NotEqual(t, "", result.Message, "locked update = %+v, want invalid with a message", result)
	// An unknown HOA is refused before anything is created.
	store = &fakeStore{hoaMissing: true}
	svc, _ = service(store, true)
	result = svc.CreateVoting(ctx, raw, now)
	assert.False(t, result.OK, "unknown HOA = %+v, want invalid", result)
	assert.Equal(t, sharedusecase.CodeInvalid, result.Code, "unknown HOA = %+v, want invalid", result)
}

func TestRequestConfirmation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	answers := json.RawMessage(`{"a1":{"q1":"FOR"}}`)

	// A pending account has no access.
	store := &fakeStore{tenant: openVoting(true), votable: votable()}
	svc, _ := service(store, false)
	result := svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, result.OK, "unapproved account must not get a confirmation link")
	// When every apartment voted there is nothing to confirm.
	store = &fakeStore{tenant: openVoting(true)}
	svc, _ = service(store, true)
	result = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, result.OK, "all voted must be refused")
	// An abstention on a voting that blocks it is refused before any link.
	store = &fakeStore{tenant: openVoting(false), votable: votable()}
	svc, mailer := service(store, true)
	abstain := json.RawMessage(`{"a1":{"q1":"ABSTAIN"}}`)
	result = svc.RequestConfirmation(ctx, "u", "v1", abstain, now)
	assert.False(t, result.OK, "blocked abstention = %+v sent=%d", result, mailer.sent)
	assert.Equal(t, 0, mailer.sent, "blocked abstention = %+v sent=%d", result, mailer.sent)
	// A link issued inside the window rate-limits the next one.
	recent := now.Add(-time.Minute)
	store = &fakeStore{tenant: openVoting(true), votable: votable(), recent: &recent}
	svc, mailer = service(store, true)
	result = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, result.OK, "rate limited = %+v sent=%d", result, mailer.sent)
	assert.Equal(t, "Wait 4 min before resending the link", result.Message, "rate limited = %+v sent=%d", result, mailer.sent)
	assert.Equal(t, 0, mailer.sent, "rate limited = %+v sent=%d", result, mailer.sent)
	// A normal request stores the answers and emails the link.
	store = &fakeStore{tenant: openVoting(true), votable: votable()}
	svc, mailer = service(store, true)
	result = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.True(t, result.OK, "requested = %+v sent=%d saved=%v", result, mailer.sent, store.saved)
	assert.Equal(t, 1, mailer.sent, "requested = %+v sent=%d saved=%v", result, mailer.sent, store.saved)
	assert.Equal(t, voting.ChoiceFor, store.saved["a1"]["q1"], "requested = %+v sent=%d saved=%v", result, mailer.sent, store.saved)
	// When the e-mail fails the pending confirmation is removed again.
	store = &fakeStore{tenant: openVoting(true), votable: votable()}
	svc, mailer = service(store, true)
	mailer.fail = true
	result = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	assert.False(t, result.OK, "failed email = %+v deleted=%v, want failed with cleanup", result, store.deleted)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "failed email = %+v deleted=%v, want failed with cleanup", result, store.deleted)
	assert.Equal(t, 1, len(store.deleted), "failed email = %+v deleted=%v, want failed with cleanup", result, store.deleted)
}

func TestConfirmVoteSingleUse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	token, err := voting.GenerateConfirmationToken()
	require.NoError(t, err)
	pending := func(owner string) *votingstore.Confirmation {
		return &votingstore.Confirmation{
			ID: "c1", VotingID: "v1", UserID: owner,
			Answers:   voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}},
			ExpiresAt: now.Add(15 * time.Minute),
		}
	}

	// Without the declaration the link is untouched and stays usable.
	store := &fakeStore{tenant: openVoting(true), votable: votable(), pending: pending("u"), castCount: 1}
	svc, _ := service(store, true)
	result := svc.ConfirmVote(ctx, "u", token, false, now)
	assert.False(t, result.OK, "without declaration = %+v casts=%d", result, store.castCalls)
	assert.Equal(t, 0, store.castCalls, "without declaration = %+v casts=%d", result, store.castCalls)
	// A confirmed ballot stores the vote; the same link cannot be used again.
	result = svc.ConfirmVote(ctx, "u", token, true, now)
	assert.True(t, result.OK, "confirmed = %+v, want one ballot for v1", result)
	assert.Equal(t, 1, result.Data.Ballots, "confirmed = %+v, want one ballot for v1", result)
	assert.Equal(t, "v1", result.Data.VotingID, "confirmed = %+v, want one ballot for v1", result)
	result = svc.ConfirmVote(ctx, "u", token, true, now)
	assert.False(t, result.OK, "a used link must not cast again")
	// Someone else's link looks like an unknown one and stays usable.
	store = &fakeStore{tenant: openVoting(true), votable: votable(), pending: pending("other"), castCount: 1}
	svc, _ = service(store, true)
	result = svc.ConfirmVote(ctx, "u", token, true, now)
	assert.False(t, result.OK, "foreign link = %+v casts=%d", result, store.castCalls)
	assert.Equal(t, 0, store.castCalls, "foreign link = %+v casts=%d", result, store.castCalls)
	result = svc.ConfirmVote(ctx, "other", token, true, now)
	assert.True(t, result.OK, "owner after foreign attempt = %+v, want ok", result)
	// An expired link is refused and dropped.
	expired := pending("u")
	expired.ExpiresAt = now.Add(-time.Minute)
	store = &fakeStore{tenant: openVoting(true), votable: votable(), pending: expired, castCount: 1}
	svc, _ = service(store, true)
	result = svc.ConfirmVote(ctx, "u", token, true, now)
	assert.False(t, result.OK, "expired = %+v deleted=%v, want refused and dropped", result, store.deleted)
	assert.NotEqual(t, 0, len(store.deleted), "expired = %+v deleted=%v, want refused and dropped", result, store.deleted)
	// A malformed token never reaches the store.
	store = &fakeStore{pending: pending("u"), castCount: 1}
	svc, _ = service(store, true)
	result = svc.ConfirmVote(ctx, "u", "not-a-token", true, now)
	assert.False(t, result.OK, "malformed token must be refused")
}

func TestTenantReadsRequireApproval(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &fakeStore{}
	svc, _ := service(store, false)
	result := svc.TenantVotings(ctx, "u", voting.TenantVisibleStatuses, now)
	assert.False(t, result.OK, "unapproved list = %+v, want forbidden", result)
	assert.Equal(t, usecase.CodeForbidden, result.Code, "unapproved list = %+v, want forbidden", result)
}

func (f *fakeStore) ListTenantVotings(_ context.Context, _ string, statuses []voting.Status) ([]voting.TenantSource, error) {
	f.lastStatuses = statuses
	if f.storeErr != nil {
		return nil, f.storeErr
	}
	return f.tenantList, nil
}

func (f *fakeStore) ListAdminVotings(_ context.Context, _ voting.ListQuery) ([]voting.ListItemSource, error) {
	if f.storeErr != nil {
		return nil, f.storeErr
	}
	return f.adminList, nil
}

func (f *fakeStore) CountVotingsByStatus(_ context.Context) (voting.StatusCountsDto, error) {
	if f.countsErr != nil {
		return voting.StatusCountsDto{}, f.countsErr
	}
	return f.statusCounts, nil
}

func (f *fakeStore) CountVoteChoices(_ context.Context, _ string) ([]voting.VoteCountRow, error) {
	if f.failStage == "counts" {
		return nil, errStoreBoom
	}
	return f.countRows, f.storeErr
}

func (f *fakeStore) SumSharesByQuestionChoice(_ context.Context, _ string) ([]voting.ShareRow, float64, error) {
	if f.failStage == "shares" {
		return nil, 0, errStoreBoom
	}
	return f.shareRows, f.participating, f.storeErr
}

func (f *fakeStore) SumHoaShares(_ context.Context, _ string) (votingstore.HoaShares, error) {
	if f.failStage == "hoaShares" {
		return votingstore.HoaShares{}, errStoreBoom
	}
	return f.hoaShares, f.storeErr
}

func (f *fakeStore) ListVotingBallots(_ context.Context, _ string) ([]voting.VoterSource, error) {
	if f.failStage == "ballots" {
		return nil, errStoreBoom
	}
	return f.ballotsList, f.storeErr
}

func (f *fakeStore) ListEligibleVoters(_ context.Context, _, _ string) ([]voting.EligibleVoterSource, error) {
	if f.failStage == "eligible" {
		return nil, errStoreBoom
	}
	return f.eligible, f.storeErr
}

func (f *fakeStore) CountHoaApartments(_ context.Context, _ string) (int, error) {
	if f.failStage == "hoaApartments" {
		return 0, errStoreBoom
	}
	return f.hoaApartments, f.storeErr
}

func (f *fakeStore) ListMeetingApartments(_ context.Context, _, _, _ string) ([]voting.OwnedApartment, error) {
	if f.failStage == "meetingApartments" {
		return nil, errStoreBoom
	}
	return f.meeting, f.storeErr
}

func (f *fakeStore) ListEligibleRecipients(_ context.Context, _ string, userIDs []string) ([]votingstore.Recipient, error) {
	if f.storeErr != nil {
		return nil, f.storeErr
	}
	if len(userIDs) == 0 {
		return f.recipients, nil
	}
	allowed := map[string]bool{}
	for _, id := range userIDs {
		allowed[id] = true
	}
	var out []votingstore.Recipient
	for _, recipient := range f.recipients {
		if allowed[recipient.ID] {
			out = append(out, recipient)
		}
	}
	return out, nil
}

func (f *fakeStore) CountAwaiting(_ context.Context, _ string, _ time.Time) (int, error) {
	return f.awaiting, f.storeErr
}

func (f *fakeStore) CountOwnedApartments(_ context.Context, _, _ string) (int, error) {
	return f.ownedCount, f.ownedErr
}

func (f *fakeStore) ListOwnBallots(_ context.Context, _ string, _ string) ([]voting.OwnBallotSource, error) {
	return f.ownBallots, f.ownBallotsErr
}
