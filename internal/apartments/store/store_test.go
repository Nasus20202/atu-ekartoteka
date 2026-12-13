package store_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestUserApartmentsAndNotifications(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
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
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Apartment.Number != "2" || list[1].Apartment.Number != "10" {
		t.Fatalf("list = %+v, want numbers 2, 10 (numeric collation)", list)
	}
	if list[0].Hoa.Name != "HOA One" || list[0].Hoa.Header == nil || *list[0].Hoa.Header != "Head" {
		t.Errorf("hoa = %+v", list[0].Hoa)
	}

	owned, err := s.FindOwnedApartment(ctx, "a1", "u")
	if err != nil || owned == nil || owned.Apartment.ID != "a1" {
		t.Errorf("owned = %+v err = %v", owned, err)
	}
	foreign, err := s.FindOwnedApartment(ctx, "foreign", "u")
	if err != nil || foreign != nil {
		t.Errorf("foreign = %+v err = %v, want nil", foreign, err)
	}

	notes, err := s.ListUserChargeNotifications(ctx, "u")
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 3 || notes[0].ID != "n1" || notes[1].ID != "n2" || notes[2].ID != "n3" {
		t.Errorf("notes = %+v, want a1 lines then a2", notes)
	}
}

func TestListUserApartmentOptions(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA One', now())`)
	exec(`INSERT INTO "Apartment" (id, number, address, building, owner, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('a1', '7', 'ul. Lipowa', '5', 'Jan Kowalski', 'h1', 'u', true, 'EXT1', 'OWN1', now())`)

	s := store.NewApartments(db)
	options, err := s.ListUserApartmentOptions(ctx, "u")
	if err != nil {
		t.Fatal(err)
	}
	if len(options) != 1 || options[0].ID != "a1" || options[0].Number != "7" || options[0].HoaName != "HOA One" {
		t.Fatalf("options = %+v", options)
	}
	if options[0].Address == nil || *options[0].Address != "ul. Lipowa" || options[0].Owner == nil || *options[0].Owner != "Jan Kowalski" {
		t.Errorf("option fields = %+v", options[0])
	}
	if none, err := s.ListUserApartmentOptions(ctx, "nobody"); err != nil || len(none) != 0 {
		t.Errorf("nobody = %+v %v", none, err)
	}
}
