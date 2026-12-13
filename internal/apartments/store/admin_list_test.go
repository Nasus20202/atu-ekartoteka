package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestAdminApartments(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	prefix := "apt-admin-"
	exec(`DELETE FROM "Apartment" WHERE id LIKE $1`, prefix+"%")
	exec(`DELETE FROM "ChargeNotification" WHERE "apartmentId" LIKE $1`, prefix+"%")
	exec(`DELETE FROM "HomeownersAssociation" WHERE id LIKE 'hoa-admin-%'`)
	cleanup := func() {
		exec(`DELETE FROM "ChargeNotification" WHERE "apartmentId" LIKE $1`, prefix+"%")
		exec(`DELETE FROM "Apartment" WHERE id LIKE $1`, prefix+"%")
		exec(`DELETE FROM "HomeownersAssociation" WHERE id LIKE 'hoa-admin-%'`)
	}
	t.Cleanup(cleanup)
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('apt-admin-user', 'admin-apt@example.com', now())
		ON CONFLICT (id) DO NOTHING`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, header, footer, "updatedAt") VALUES
		('hoa-admin-1', 'ext-admin-1', 'Admin HOA', 'Head', 'Foot', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, building, address, owner, email, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, 'hoa-admin-1', $7, $8, $1, $1, now())`
	exec(apartment, prefix+"2", "10", "A", "Lipowa", "Jan", nil, nil, true)
	exec(apartment, prefix+"1", "2", "A", "Lipowa", "Anna", "anna@example.com", "apt-admin-user", true)
	exec(apartment, prefix+"3", "1", nil, "Inna", "Piotr", "piotr@example.com", nil, false)
	exec(`INSERT INTO "ChargeNotification" (id, "lineNo", "apartmentId", description, quantity, unit, "unitPrice", "totalAmount", "updatedAt")
		VALUES ('apt-admin-n1', 1, $1, 'x', 1, 'szt', 1, 1, now())`, prefix+"1")

	s := store.NewApartments(db)
	filter := store.AdminListFilter{HoaID: "hoa-admin-1", Order: "asc"}
	list, total, err := s.ListAdminApartments(ctx, filter, 20, 0)
	require.NoError(t, err)
	require.Equal(t, int64(3), total, "list = %+v total = %d, want null building first, then numbers 2, 10", list, total)
	require.Equal(t, 3, len(list), "list = %+v total = %d, want null building first, then numbers 2, 10", list, total)
	require.Equal(t, prefix+"3", list[0].ID, "list = %+v total = %d, want null building first, then numbers 2, 10", list, total)
	require.Equal(t, prefix+"1", list[1].ID, "list = %+v total = %d, want null building first, then numbers 2, 10", list, total)
	require.Equal(t, prefix+"2", list[2].ID, "list = %+v total = %d, want null building first, then numbers 2, 10", list, total)

	search := filter
	search.Search = apartments.BuildSearch("lipowa")
	_, total, err = s.ListAdminApartments(ctx, search, 20, 0)
	assert.NoError(t, err, "search lipowa = %d err %v, want 2", total, err)
	assert.Equal(t, int64(2), total, "search lipowa = %d err %v, want 2", total, err)
	search.Search = apartments.BuildSearch("A/2")
	list, total, err = s.ListAdminApartments(ctx, search, 20, 0)
	assert.NoError(t, err, "search A/2 = %+v total %d err %v, want only apt 1", list, total, err)
	assert.Equal(t, int64(1), total, "search A/2 = %+v total %d err %v, want only apt 1", list, total, err)
	assert.Equal(t, 1, len(list), "search A/2 = %+v total %d err %v, want only apt 1", list, total, err)
	assert.Equal(t, prefix+"1", list[0].ID, "search A/2 = %+v total %d err %v, want only apt 1", list, total, err)
	search.Search = apartments.BuildSearch("")
	search.ActiveOnly = true
	_, total, err = s.ListAdminApartments(ctx, search, 20, 0)
	assert.NoError(t, err, "activeOnly = %d err %v, want 2", total, err)
	assert.Equal(t, int64(2), total, "activeOnly = %d err %v, want 2", total, err)
	search.ActiveOnly = false
	search.AssignableTo = "apt-admin-user"
	_, total, err = s.ListAdminApartments(ctx, search, 20, 0)
	assert.NoError(t, err, "assignableTo = %d err %v, want 3 (free plus own)", total, err)
	assert.Equal(t, int64(3), total, "assignableTo = %d err %v, want 3 (free plus own)", total, err)

	notice, err := s.FindHoaNotice(ctx, "hoa-admin-1")
	assert.NoError(t, err, "notice = %+v err = %v", notice, err)
	assert.NotNil(t, notice, "notice = %+v err = %v", notice, err)
	assert.NotNil(t, notice.Header, "notice = %+v err = %v", notice, err)
	assert.Equal(t, "Head", *notice.Header, "notice = %+v err = %v", notice, err)

	detail, err := s.FindAdminApartment(ctx, prefix+"1")
	require.NoError(t, err, "detail = %+v err = %v", detail, err)
	require.NotNil(t, detail, "detail = %+v err = %v", detail, err)
	require.NotNil(t, detail.User, "detail = %+v err = %v", detail, err)
	require.Equal(t, "admin-apt@example.com", detail.User.Email, "detail = %+v err = %v", detail, err)
	assert.Equal(t, "Admin HOA", detail.Hoa.Name, "hoa = %+v", detail.Hoa)
	notes, err := s.ListApartmentChargeNotifications(ctx, prefix+"1")
	assert.NoError(t, err, "notes = %+v err = %v", notes, err)
	assert.Equal(t, 1, len(notes), "notes = %+v err = %v", notes, err)

	updated, err := s.SetApartmentActive(ctx, prefix+"3", true)
	assert.NoError(t, err, "updated = %+v err = %v", updated, err)
	assert.NotNil(t, updated, "updated = %+v err = %v", updated, err)
	assert.True(t, updated.IsActive, "updated = %+v err = %v", updated, err)
	missing, err := s.SetApartmentActive(ctx, prefix+"gone", true)
	assert.NoError(t, err, "missing = %+v err = %v, want nil, nil", missing, err)
	assert.Nil(t, missing, "missing = %+v err = %v, want nil, nil", missing, err)

	// Unassigned: the free apartment with an unused email is creatable, the
	// assigned one is not listed at all.
	hoaIDs, totalH, err := s.HoaIDsWithUnassigned(ctx, []string{"anna@example.com"}, false, 10, 0)
	require.NoError(t, err)
	found := false
	for _, id := range hoaIDs {
		if id == "hoa-admin-1" {
			found = true
		}
	}
	assert.True(t, found, "hoaIDs = %v total = %d", hoaIDs, totalH)
	assert.GreaterOrEqual(t, totalH, int64(1), "hoaIDs = %v total = %d", hoaIDs, totalH)
	rows, err := s.ListUnassignedApartments(ctx, []string{"hoa-admin-1"}, []string{"anna@example.com"}, false)
	require.NoError(t, err)
	sawFree, sawAssigned := false, false
	for _, row := range rows {
		if row.ID == prefix+"3" {
			sawFree = true
		}
		if row.ID == prefix+"1" {
			sawAssigned = true
		}
	}
	assert.True(t, sawFree, "unassigned rows = %+v, want free only", rows)
	assert.False(t, sawAssigned, "unassigned rows = %+v, want free only", rows)
	keys, err := s.AssignedAddressKeysOf(ctx, []string{"hoa-admin-1"})
	assert.NoError(t, err, "keys = %+v err = %v", keys, err)
	assert.Equal(t, 1, len(keys), "keys = %+v err = %v", keys, err)
	assert.Equal(t, "2", keys[0].Number, "keys = %+v err = %v", keys, err)
}
