package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	"github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

func TestUsersStoreMethodsFailOnCancelledContext(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewUsers(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	now := time.Now()
	ids := []string{"a1"}
	account := store.NewAccount{Email: "x@example.com", Role: users.RoleTenant, Status: users.StatusPending, Now: now}

	checks := map[string]func() error{
		"ListAdminUsers": func() error {
			_, _, err := s.ListAdminUsers(ctx, admin.UsersQuery{})
			return err
		},
		"UpdateStatus": func() error {
			_, _, err := s.UpdateStatus(ctx, "u1", users.StatusApproved, &ids, now)
			return err
		},
		"CreateWithApartments": func() error {
			_, err := s.CreateWithApartments(ctx, account, ids)
			return err
		},
		"FindByEmail": func() error {
			_, err := s.FindByEmail(ctx, "x@example.com")
			return err
		},
		"FindByID": func() error {
			_, err := s.FindByID(ctx, "u1")
			return err
		},
		"FindSessionFields": func() error {
			_, err := s.FindSessionFields(ctx, "u1")
			return err
		},
		"Create": func() error {
			_, err := s.Create(ctx, account)
			return err
		},
		"CreateFirstAdmin": func() error {
			_, err := s.CreateFirstAdmin(ctx, account)
			return err
		},
		"UpdateProfile": func() error {
			_, err := s.UpdateProfile(ctx, "u1", store.ProfileChange{Now: now})
			return err
		},
		"FindAdminEmails": func() error {
			_, err := s.FindAdminEmails(ctx)
			return err
		},
		"DefaultApartmentID": func() error {
			_, _, err := s.DefaultApartmentID(ctx, "u1")
			return err
		},
		"ListAllUserEmails": func() error {
			_, err := s.ListAllUserEmails(ctx)
			return err
		},
	}
	for name, check := range checks {
		err := check()
		require.Error(t, err, "%s with cancelled context: want error", name)
	}
}
