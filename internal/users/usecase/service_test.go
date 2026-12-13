package usecase

import (
	"context"
	"errors"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

var testNow = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

type fakeUsers struct {
	byEmail    map[string]*users.User
	byID       map[string]*users.User
	created    []userstore.NewAccount
	withApts   []userstore.NewAccount
	aptIDs     [][]string
	list       []users.DtoSource
	total      int64
	listQuery  admin.UsersQuery
	updated    *users.User
	owned      []apartments.Apartment
	err        error
	failCreate bool
	createNil  bool
	updateErr  error
	updateNil  bool
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (*users.User, error) {
	return f.byEmail[email], f.err
}

func (f *fakeUsers) FindByID(_ context.Context, id string) (*users.User, error) {
	return f.byID[id], f.err
}

func (f *fakeUsers) Create(_ context.Context, account userstore.NewAccount) (*users.User, error) {
	f.created = append(f.created, account)
	if f.createNil {
		return nil, nil
	}
	if f.failCreate {
		return nil, errors.New("create failed")
	}
	if f.err != nil {
		return nil, f.err
	}
	return &users.User{
		ID: "new-id", Email: account.Email, Name: account.Name, Role: account.Role,
		Status: account.Status, MustChangePassword: account.MustChangePassword,
		CreatedAt: testNow, UpdatedAt: testNow,
	}, nil
}

func (f *fakeUsers) CreateWithApartments(_ context.Context, account userstore.NewAccount, apartmentIDs []string) (*users.User, error) {
	f.withApts = append(f.withApts, account)
	f.aptIDs = append(f.aptIDs, apartmentIDs)
	if f.failCreate {
		return nil, errors.New("create with apartments failed")
	}
	if f.err != nil {
		return nil, f.err
	}
	return &users.User{ID: "bulk-id", Email: account.Email, Role: account.Role, Status: account.Status}, nil
}

func (f *fakeUsers) ListAdminUsers(_ context.Context, query admin.UsersQuery) ([]users.DtoSource, int64, error) {
	f.listQuery = query
	return f.list, f.total, f.err
}

func (f *fakeUsers) UpdateStatus(_ context.Context, _ string, status users.Status, _ *[]string, _ time.Time) (*users.User, []apartments.Apartment, error) {
	if f.updateErr != nil {
		return nil, nil, f.updateErr
	}
	if f.updateNil {
		return nil, f.owned, nil
	}
	if f.err != nil {
		return nil, nil, f.err
	}
	updated := *f.updated
	updated.Status = status
	return &updated, f.owned, nil
}

type fakeApartments struct {
	availability apartments.Availability
	availIDs     []string
	unassigned   []apartments.UnassignedApartment
	assignCount  int64
	assignedTo   string
	err          error
	assignErr    error
}

func (f *fakeApartments) Availability(_ context.Context, ids []string, _ string) (apartments.Availability, error) {
	f.availIDs = ids
	return f.availability, f.err
}

func (f *fakeApartments) ListUnassignedByIDs(_ context.Context, _ []string) ([]apartments.UnassignedApartment, error) {
	return f.unassigned, f.err
}

func (f *fakeApartments) AssignUnassigned(_ context.Context, userID string, _ []string, _ time.Time) (int64, error) {
	f.assignedTo = userID
	if f.assignErr != nil {
		return 0, f.assignErr
	}
	return f.assignCount, f.err
}

type fakeMailer struct {
	mu            sync.Mutex
	approvedFail  bool
	approvedTo    []string
	activationTo  []string
	activationPw  []string
	activationErr bool
}

func (f *fakeMailer) SendAccountApproved(_ context.Context, to, _ string) email.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.approvedTo = append(f.approvedTo, to)
	if f.approvedFail {
		return email.Result{OK: false, Reason: email.ReasonSendFailed}
	}
	return email.Result{OK: true}
}

func (f *fakeMailer) SendAccountActivation(_ context.Context, to, tempPassword, _ string) email.Result {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.activationTo = append(f.activationTo, to)
	f.activationPw = append(f.activationPw, tempPassword)
	if f.activationErr {
		return email.Result{OK: false, Reason: email.ReasonSendFailed}
	}
	return email.Result{OK: true}
}

type fakeMetrics struct {
	statuses    []string
	invites     telemetry.InviteCounts
	assignments telemetry.AssignmentCounts
}

func (f *fakeMetrics) RecordAccountStatusChange(_ context.Context, status string) {
	f.statuses = append(f.statuses, status)
}

func (f *fakeMetrics) RecordInvites(_ context.Context, counts telemetry.InviteCounts) {
	f.invites = counts
}

func (f *fakeMetrics) RecordAssignments(_ context.Context, counts telemetry.AssignmentCounts) {
	f.assignments = counts
}

var errFake = errors.New("fake failure")

func newService(users *fakeUsers, apts *fakeApartments, mail *fakeMailer, metrics *fakeMetrics) *Service {
	return &Service{
		Users: users, Apartments: apts, Mail: mail, Metrics: metrics,
		Now: func() time.Time { return testNow },
	}
}

func TestListValidationAndPage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	usersFake := &fakeUsers{total: 7}
	svc := newService(usersFake, &fakeApartments{}, &fakeMailer{}, &fakeMetrics{})

	for params, want := range map[string]string{
		"role=BOSS":      InvalidRoleMessage,
		"status=NOPE":    InvalidStatusMessage,
		"sort=wat":       InvalidSortingMessage,
		"order=sideways": InvalidSortingMessage,
	} {
		result := svc.List(ctx, parseQuery(t, params))
		assert.False(t, result.OK, "%s: got %+v, want invalid %q", params, result, want)
		assert.Equal(t, want, result.Message, "%s: got %+v, want invalid %q", params, result, want)
	}

	// role=ADMIN ignores the status parameter, as the old route did.
	result := svc.List(ctx, parseQuery(t, "role=ADMIN&status=NOPE&page=2&limit=3&search=%20anna%20"))
	require.True(t, result.OK, "admin list: %+v", result)
	assert.Equal(t, users.RoleAdmin, usersFake.listQuery.Role, "query = %+v, want ADMIN without status", usersFake.listQuery)
	assert.Nil(t, usersFake.listQuery.Status, "query = %+v, want ADMIN without status", usersFake.listQuery)
	assert.NotNil(t, usersFake.listQuery.Search, "search = %v, want trimmed anna", usersFake.listQuery.Search)
	assert.Equal(t, "anna", *usersFake.listQuery.Search, "search = %v, want trimmed anna", usersFake.listQuery.Search)
	assert.Equal(t, (admin.Pagination{Page: 2, Limit: 3, Total: 7, TotalPages: 3}), result.Data.Pagination, "pagination = %+v", result.Data.Pagination)
	assert.NotNil(t, result.Data.Users, "users must be an empty list, not null")
}

func parseQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	values, err := url.ParseQuery(raw)
	require.NoError(t, err)
	return values
}
