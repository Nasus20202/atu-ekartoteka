package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestApartmentsStoreMethodsFailOnCancelledContext(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewApartments(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	now := time.Now()
	w := db.Writer()

	checks := map[string]func() error{
		"ListAdminApartments": func() error {
			_, _, err := s.ListAdminApartments(ctx, store.AdminListFilter{}, 10, 0)
			return err
		},
		"FindHoaNotice": func() error {
			_, err := s.FindHoaNotice(ctx, "h1")
			return err
		},
		"FindAdminApartment": func() error {
			_, err := s.FindAdminApartment(ctx, "a1")
			return err
		},
		"ListApartmentChargeNotifications": func() error {
			_, err := s.ListApartmentChargeNotifications(ctx, "a1")
			return err
		},
		"SetApartmentActive": func() error {
			_, err := s.SetApartmentActive(ctx, "a1", true)
			return err
		},
		"Availability": func() error {
			_, err := s.Availability(ctx, []string{"a1"}, "u1")
			return err
		},
		"ListUnassignedByIDs": func() error {
			_, err := s.ListUnassignedByIDs(ctx, []string{"a1"})
			return err
		},
		"AssignUnassigned": func() error {
			_, err := s.AssignUnassigned(ctx, "u1", []string{"a1"}, now)
			return err
		},
		"ListImportApartments": func() error {
			_, err := s.ListImportApartments(ctx, w, "h1")
			return err
		},
		"CreateImportApartments": func() error {
			return s.CreateImportApartments(ctx, w, []apartments.Apartment{{ID: "a1"}})
		},
		"UpdateImportApartment": func() error {
			return s.UpdateImportApartment(ctx, w, apartments.Apartment{ID: "a1"})
		},
		"DeactivateImportApartments": func() error {
			_, err := s.DeactivateImportApartments(ctx, w, []string{"a1"})
			return err
		},
		"ListUserApartments": func() error {
			_, err := s.ListUserApartments(ctx, "u1")
			return err
		},
		"FindOwnedApartment": func() error {
			_, err := s.FindOwnedApartment(ctx, "a1", "u1")
			return err
		},
		"ListUserApartmentOptions": func() error {
			_, err := s.ListUserApartmentOptions(ctx, "u1")
			return err
		},
		"ListUserChargeNotifications": func() error {
			_, err := s.ListUserChargeNotifications(ctx, "u1")
			return err
		},
		"ListUnassignedApartments": func() error {
			_, err := s.ListUnassignedApartments(ctx, []string{"h1"}, []string{"a@example.com"}, false)
			return err
		},
		"HoaIDsWithUnassigned": func() error {
			_, _, err := s.HoaIDsWithUnassigned(ctx, []string{"a@example.com"}, false, 10, 0)
			return err
		},
		"AssignedAddressKeysOf": func() error {
			_, err := s.AssignedAddressKeysOf(ctx, []string{"h1"})
			return err
		},
	}
	for name, check := range checks {
		err := check()
		require.Error(t, err, "%s with cancelled context: want error", name)
	}
}
