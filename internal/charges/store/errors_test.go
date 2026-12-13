package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestChargesStoreMethodsFailOnCancelledContext(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewCharges(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := db.Writer()

	checks := map[string]func() error{
		"ListImportCharges": func() error {
			_, err := s.ListImportCharges(ctx, w, []string{"a1"}, []string{"202501"}, []int32{1})
			return err
		},
		"CreateImportCharges": func() error {
			return s.CreateImportCharges(ctx, w, []charges.Charge{{ID: "c1"}})
		},
		"UpdateImportCharge": func() error {
			return s.UpdateImportCharge(ctx, w, charges.Charge{ID: "c1"})
		},
		"ListChargesForPairs": func() error {
			_, err := s.ListChargesForPairs(ctx, w, []string{"a1"}, []string{"202501"})
			return err
		},
		"DeleteChargesByIDs": func() error {
			_, err := s.DeleteChargesByIDs(ctx, w, []string{"c1"})
			return err
		},
		"DeleteHoaCharges": func() error {
			_, err := s.DeleteHoaCharges(ctx, w, "h1")
			return err
		},
		"ListStoredChargesByHoa": func() error {
			_, err := s.ListStoredChargesByHoa(ctx, "h1")
			return err
		},
		"ListImportNotifications": func() error {
			_, err := s.ListImportNotifications(ctx, w, "h1")
			return err
		},
		"CreateImportNotifications": func() error {
			return s.CreateImportNotifications(ctx, w, []charges.Notification{{ID: "n1"}})
		},
		"UpdateImportNotification": func() error {
			return s.UpdateImportNotification(ctx, w, charges.Notification{ID: "n1"})
		},
		"DeleteNotificationsByIDs": func() error {
			_, err := s.DeleteNotificationsByIDs(ctx, w, []string{"n1"})
			return err
		},
		"DeleteHoaNotifications": func() error {
			_, err := s.DeleteHoaNotifications(ctx, w, "h1")
			return err
		},
		"MonthlyChargeSumsOn": func() error {
			_, err := s.MonthlyChargeSumsOn(ctx, w, []string{"a1"}, "202501", nil)
			return err
		},
		"TotalsByPeriod": func() error {
			_, err := s.TotalsByPeriod(ctx, "u1", "202501", []string{"202501"})
			return err
		},
		"MonthlyChargeSums": func() error {
			_, err := s.MonthlyChargeSums(ctx, []string{"a1"}, "202501", nil)
			return err
		},
		"ListUserCharges": func() error {
			_, err := s.ListUserCharges(ctx, "u1", "202501", "202512")
			return err
		},
		"ListApartmentCharges": func() error {
			_, err := s.ListApartmentCharges(ctx, "a1", "202501", "202512")
			return err
		},
		"ListAllApartmentCharges": func() error {
			_, err := s.ListAllApartmentCharges(ctx, "a1")
			return err
		},
	}
	for name, check := range checks {
		err := check()
		require.Error(t, err, "%s with cancelled context: want error", name)
	}
}
