package store_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestAdminApartments(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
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
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(list) != 3 || list[0].ID != prefix+"3" || list[1].ID != prefix+"1" || list[2].ID != prefix+"2" {
		t.Fatalf("list = %+v total = %d, want null building first, then numbers 2, 10", list, total)
	}

	search := filter
	search.Search = apartments.BuildSearch("lipowa")
	_, total, err = s.ListAdminApartments(ctx, search, 20, 0)
	if err != nil || total != 2 {
		t.Errorf("search lipowa = %d err %v, want 2", total, err)
	}
	search.Search = apartments.BuildSearch("A/2")
	list, total, err = s.ListAdminApartments(ctx, search, 20, 0)
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != prefix+"1" {
		t.Errorf("search A/2 = %+v total %d err %v, want only apt 1", list, total, err)
	}
	search.Search = apartments.BuildSearch("")
	search.ActiveOnly = true
	_, total, err = s.ListAdminApartments(ctx, search, 20, 0)
	if err != nil || total != 2 {
		t.Errorf("activeOnly = %d err %v, want 2", total, err)
	}
	search.ActiveOnly = false
	search.AssignableTo = "apt-admin-user"
	_, total, err = s.ListAdminApartments(ctx, search, 20, 0)
	if err != nil || total != 3 {
		t.Errorf("assignableTo = %d err %v, want 3 (free plus own)", total, err)
	}

	notice, err := s.FindHoaNotice(ctx, "hoa-admin-1")
	if err != nil || notice == nil || notice.Header == nil || *notice.Header != "Head" {
		t.Errorf("notice = %+v err = %v", notice, err)
	}

	detail, err := s.FindAdminApartment(ctx, prefix+"1")
	if err != nil || detail == nil || detail.User == nil || detail.User.Email != "admin-apt@example.com" {
		t.Fatalf("detail = %+v err = %v", detail, err)
	}
	if detail.Hoa.Name != "Admin HOA" {
		t.Errorf("hoa = %+v", detail.Hoa)
	}
	notes, err := s.ListApartmentChargeNotifications(ctx, prefix+"1")
	if err != nil || len(notes) != 1 {
		t.Errorf("notes = %+v err = %v", notes, err)
	}

	updated, err := s.SetApartmentActive(ctx, prefix+"3", true)
	if err != nil || updated == nil || !updated.IsActive {
		t.Errorf("updated = %+v err = %v", updated, err)
	}
	missing, err := s.SetApartmentActive(ctx, prefix+"gone", true)
	if err != nil || missing != nil {
		t.Errorf("missing = %+v err = %v, want nil, nil", missing, err)
	}

	// Unassigned: the free apartment with an unused email is creatable, the
	// assigned one is not listed at all.
	hoaIDs, totalH, err := s.HoaIDsWithUnassigned(ctx, []string{"anna@example.com"}, false, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, id := range hoaIDs {
		if id == "hoa-admin-1" {
			found = true
		}
	}
	if !found || totalH < 1 {
		t.Errorf("hoaIDs = %v total = %d", hoaIDs, totalH)
	}
	rows, err := s.ListUnassignedApartments(ctx, []string{"hoa-admin-1"}, []string{"anna@example.com"}, false)
	if err != nil {
		t.Fatal(err)
	}
	sawFree, sawAssigned := false, false
	for _, row := range rows {
		if row.ID == prefix+"3" {
			sawFree = true
		}
		if row.ID == prefix+"1" {
			sawAssigned = true
		}
	}
	if !sawFree || sawAssigned {
		t.Errorf("unassigned rows = %+v, want free only", rows)
	}
	keys, err := s.AssignedAddressKeysOf(ctx, []string{"hoa-admin-1"})
	if err != nil || len(keys) != 1 || keys[0].Number != "2" {
		t.Errorf("keys = %+v err = %v", keys, err)
	}
}
