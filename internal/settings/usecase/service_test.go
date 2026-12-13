package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settings"
)

type fakeStore struct {
	all     settings.All
	updated settings.Values
	err     error
}

var errFake = errors.New("fake failure")

func (f *fakeStore) All(context.Context) (settings.All, error) { return f.all, f.err }

func (f *fakeStore) PrivacyPolicy(context.Context) (*string, error) {
	return f.all.PrivacyPolicy, f.err
}

func (f *fakeStore) Update(_ context.Context, values settings.Values, _ time.Time) (settings.Values, error) {
	f.updated = values
	return values, f.err
}

func newService(store *fakeStore) *Service {
	return &Service{Settings: store, Now: func() time.Time { return time.Unix(0, 0) }}
}

func TestAllAndPrivacy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	policy := "Polityka"
	svc := newService(&fakeStore{all: settings.All{TenantHistoryYearsBack: 5, PrivacyPolicy: &policy}})

	result := svc.All(ctx)
	require.True(t, result.OK, "all: %+v", result)
	require.Equal(t, 5, result.Data.TenantHistoryYearsBack, "all: %+v", result)
	require.NotNil(t, result.Data.PrivacyPolicy, "all: %+v", result)
	require.Equal(t, policy, *result.Data.PrivacyPolicy, "all: %+v", result)
	result2 := svc.PrivacyPolicy(ctx)
	require.True(t, result2.OK, "privacy: %+v", result2)
	require.NotNil(t, result2.Data, "privacy: %+v", result2)
	require.Equal(t, policy, *result2.Data, "privacy: %+v", result2)

	svc = newService(&fakeStore{err: errFake})
	result = svc.All(ctx)
	assert.False(t, result.OK, "load failure: %+v, want %q", result, LoadFailedMessage)
	assert.Equal(t, LoadFailedMessage, result.Message, "load failure: %+v, want %q", result, LoadFailedMessage)
}

func TestUpdateValidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &fakeStore{}
	svc := newService(store)

	cases := []struct {
		name string
		body string
		want string
	}{
		{"empty", `{}`, InvalidSettingsMessage},
		{"not an object", `[1]`, InvalidSettingsMessage},
		{"unknown key", `{"nope":1}`, InvalidSettingsMessage},
		{"years out of range", `{"tenantHistoryYearsBack":21}`, InvalidSettingsMessage},
		{"years not a number", `{"tenantHistoryYearsBack":"2"}`, InvalidSettingsMessage},
		{"policy not a string", `{"privacyPolicy":3}`, InvalidSettingsMessage},
		{"placeholders", `{"privacyPolicy":"[[nazwa]]"}`, settings.UnresolvedPlaceholdersMessage},
		{"too long", `{"privacyPolicy":"` + strings.Repeat("a", settings.PrivacyPolicyMaxLength+1) + `"}`, settings.PolicyTooLongMessage},
	}
	for _, tc := range cases {
		result := svc.Update(ctx, json.RawMessage(tc.body))
		assert.False(t, result.OK, "%s: got %+v, want %q", tc.name, result, tc.want)
		assert.Equal(t, tc.want, result.Message, "%s: got %+v, want %q", tc.name, result, tc.want)
	}
}

func TestUpdateStoresPartialValues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &fakeStore{}
	svc := newService(store)

	result := svc.Update(ctx, json.RawMessage(`{"tenantHistoryYearsBack":3,"privacyPolicy":"  Tekst  "}`))
	require.True(t, result.OK, "update: %+v", result)
	assert.NotNil(t, store.updated.TenantHistoryYearsBack, "years = %v, want 3", store.updated.TenantHistoryYearsBack)
	assert.Equal(t, 3, *store.updated.TenantHistoryYearsBack, "years = %v, want 3", store.updated.TenantHistoryYearsBack)
	assert.True(t, store.updated.HasPrivacyPolicy, "policy = %v, want trimmed Tekst", store.updated.PrivacyPolicy)
	assert.NotNil(t, store.updated.PrivacyPolicy, "policy = %v, want trimmed Tekst", store.updated.PrivacyPolicy)
	assert.Equal(t, "Tekst", *store.updated.PrivacyPolicy, "policy = %v, want trimmed Tekst", store.updated.PrivacyPolicy)

	// An empty policy unpublishes: stored as nil but marked as set.
	result = svc.Update(ctx, json.RawMessage(`{"privacyPolicy":"  "}`))
	require.True(t, result.OK, "unpublish: %+v policy=%v", result, store.updated.PrivacyPolicy)
	require.True(t, store.updated.HasPrivacyPolicy, "unpublish: %+v policy=%v", result, store.updated.PrivacyPolicy)
	require.Nil(t, store.updated.PrivacyPolicy, "unpublish: %+v policy=%v", result, store.updated.PrivacyPolicy)
	assert.Nil(t, store.updated.TenantHistoryYearsBack, "years must stay unset, got %v", store.updated.TenantHistoryYearsBack)

	store.err = errFake
	result = svc.Update(ctx, json.RawMessage(`{"tenantHistoryYearsBack":1}`))
	assert.False(t, result.OK, "save failure: %+v, want %q", result, SaveFailedMessage)
	assert.Equal(t, SaveFailedMessage, result.Message, "save failure: %+v, want %q", result, SaveFailedMessage)
}
