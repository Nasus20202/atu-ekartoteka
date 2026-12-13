package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestUserApartmentsAndNotifications(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now()), ('other', 'o@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, header, footer, "updatedAt")
		VALUES ('h1', 'h1', 'HOA One', 'Head', 'Foot', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $2, 'h1', $3, true, $1, $1, now())`
	exec(apartment, "a2", "10", "u")
	exec(apartment, "a1", "2", "u")
	exec(apartment, "foreign", "1", "other")
	notification := `INSERT INTO "ChargeNotification" (id, "lineNo", "apartmentId", description, quantity, unit, "unitPrice", "totalAmount", "updatedAt")
		VALUES ($1, $2, $3, 'x', 1, 'szt', 1, 1, now())`
	exec(notification, "n2", 2, "a1")
	exec(notification, "n1", 1, "a1")
	exec(notification, "n3", 1, "a2")
	exec(notification, "nf", 1, "foreign")

	s := store.NewApartments(db)
	list, err := s.ListUserApartments(ctx, "u")
	require.NoError(t, err)
	require.Equal(t, 2, len(list), "list = %+v, want numbers 2, 10 (numeric collation)", list)
	require.Equal(t, "2", list[0].Apartment.Number, "list = %+v, want numbers 2, 10 (numeric collation)", list)
	require.Equal(t, "10", list[1].Apartment.Number, "list = %+v, want numbers 2, 10 (numeric collation)", list)
	assert.Equal(t, "HOA One", list[0].Hoa.Name, "hoa = %+v", list[0].Hoa)
	assert.NotNil(t, list[0].Hoa.Header, "hoa = %+v", list[0].Hoa)
	assert.Equal(t, "Head", *list[0].Hoa.Header, "hoa = %+v", list[0].Hoa)

	owned, err := s.FindOwnedApartment(ctx, "a1", "u")
	assert.NoError(t, err, "owned = %+v err = %v", owned, err)
	assert.NotNil(t, owned, "owned = %+v err = %v", owned, err)
	assert.Equal(t, "a1", owned.Apartment.ID, "owned = %+v err = %v", owned, err)
	foreign, err := s.FindOwnedApartment(ctx, "foreign", "u")
	assert.NoError(t, err, "foreign = %+v err = %v, want nil", foreign, err)
	assert.Nil(t, foreign, "foreign = %+v err = %v, want nil", foreign, err)

	notes, err := s.ListUserChargeNotifications(ctx, "u")
	require.NoError(t, err)
	assert.Equal(t, 3, len(notes), "notes = %+v, want a1 lines then a2", notes)
	assert.Equal(t, "n1", notes[0].ID, "notes = %+v, want a1 lines then a2", notes)
	assert.Equal(t, "n2", notes[1].ID, "notes = %+v, want a1 lines then a2", notes)
	assert.Equal(t, "n3", notes[2].ID, "notes = %+v, want a1 lines then a2", notes)
}

func TestListUserApartmentOptions(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA One', now())`)
	exec(`INSERT INTO "Apartment" (id, number, address, building, owner, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('a1', '7', 'ul. Lipowa', '5', 'Jan Kowalski', 'h1', 'u', true, 'EXT1', 'OWN1', now())`)

	s := store.NewApartments(db)
	options, err := s.ListUserApartmentOptions(ctx, "u")
	require.NoError(t, err)
	require.Equal(t, 1, len(options), "options = %+v", options)
	require.Equal(t, "a1", options[0].ID, "options = %+v", options)
	require.Equal(t, "7", options[0].Number, "options = %+v", options)
	require.Equal(t, "HOA One", options[0].HoaName, "options = %+v", options)
	assert.NotNil(t, options[0].Address, "option fields = %+v", options[0])
	assert.Equal(t, "ul. Lipowa", *options[0].Address, "option fields = %+v", options[0])
	assert.NotNil(t, options[0].Owner, "option fields = %+v", options[0])
	assert.Equal(t, "Jan Kowalski", *options[0].Owner, "option fields = %+v", options[0])
	none, err := s.ListUserApartmentOptions(ctx, "nobody")
	assert.NoError(t, err, "nobody = %+v %v", none, err)
	assert.Equal(t, 0, len(none), "nobody = %+v %v", none, err)
}
