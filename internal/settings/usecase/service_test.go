package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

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
	ctx := context.Background()
	policy := "Polityka"
	svc := newService(&fakeStore{all: settings.All{TenantHistoryYearsBack: 5, PrivacyPolicy: &policy}})

	result := svc.All(ctx)
	if !result.OK || result.Data.TenantHistoryYearsBack != 5 || result.Data.PrivacyPolicy == nil || *result.Data.PrivacyPolicy != policy {
		t.Fatalf("all: %+v", result)
	}
	result2 := svc.PrivacyPolicy(ctx)
	if !result2.OK || result2.Data == nil || *result2.Data != policy {
		t.Fatalf("privacy: %+v", result2)
	}

	svc = newService(&fakeStore{err: errFake})
	if result := svc.All(ctx); result.OK || result.Message != LoadFailedMessage {
		t.Errorf("load failure: %+v, want %q", result, LoadFailedMessage)
	}
}

func TestUpdateValidation(t *testing.T) {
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
		if result.OK || result.Message != tc.want {
			t.Errorf("%s: got %+v, want %q", tc.name, result, tc.want)
		}
	}
}

func TestUpdateStoresPartialValues(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{}
	svc := newService(store)

	result := svc.Update(ctx, json.RawMessage(`{"tenantHistoryYearsBack":3,"privacyPolicy":"  Tekst  "}`))
	if !result.OK {
		t.Fatalf("update: %+v", result)
	}
	if store.updated.TenantHistoryYearsBack == nil || *store.updated.TenantHistoryYearsBack != 3 {
		t.Errorf("years = %v, want 3", store.updated.TenantHistoryYearsBack)
	}
	if !store.updated.HasPrivacyPolicy || store.updated.PrivacyPolicy == nil || *store.updated.PrivacyPolicy != "Tekst" {
		t.Errorf("policy = %v, want trimmed Tekst", store.updated.PrivacyPolicy)
	}

	// An empty policy unpublishes: stored as nil but marked as set.
	result = svc.Update(ctx, json.RawMessage(`{"privacyPolicy":"  "}`))
	if !result.OK || !store.updated.HasPrivacyPolicy || store.updated.PrivacyPolicy != nil {
		t.Fatalf("unpublish: %+v policy=%v", result, store.updated.PrivacyPolicy)
	}
	if store.updated.TenantHistoryYearsBack != nil {
		t.Errorf("years must stay unset, got %v", store.updated.TenantHistoryYearsBack)
	}

	store.err = errFake
	result = svc.Update(ctx, json.RawMessage(`{"tenantHistoryYearsBack":1}`))
	if result.OK || result.Message != SaveFailedMessage {
		t.Errorf("save failure: %+v, want %q", result, SaveFailedMessage)
	}
}
