package parse

import (
	"encoding/json"
	"strings"
	"testing"
)

func parseLok(t *testing.T, text string) []ApartmentEntry {
	t.Helper()
	entries, err := Apartments(encode(t, text))
	if err != nil {
		t.Fatalf("Apartments: %v", err)
	}
	return entries
}

func TestParseApartments(t *testing.T) {
	entries := parseLok(t, "W1#Jan Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com##50.5#250\n")
	if len(entries) != 1 {
		t.Fatalf("13-field row: %d entries", len(entries))
	}

	e := parseLok(t, "W1#Jan Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com###50.5#250\n")[0]
	want := ApartmentEntry{ExternalOwnerID: "W1", ExternalApartmentID: "EXT001", Owner: "Jan Kowalski", Email: "jan@example.com",
		Address: "ul. Testowa", Building: "1", Number: "1", PostalCode: "00-001", City: "Warszawa",
		ShareNumerator: 50.5, ShareDenominator: 250, IsOwner: true}
	if e != want {
		t.Errorf("fields: %+v", e)
	}

	owners := parseLok(t, "W1#Owner#owner@example.com#EXT001#Address#1#1#00-001#City####50#250\nL1#Tenant#tenant@example.com#EXT001#Address#1#1#00-001#City####50#250\n")
	if len(owners) != 2 || !owners[0].IsOwner || owners[1].IsOwner {
		t.Errorf("owner detection: %+v", owners)
	}

	e = parseLok(t, "W1#Owner##EXT001#Address#1#1#00-001#City#owner@example.com###50.5#250.75\n")[0]
	if e.ShareNumerator != 50.5 || e.ShareDenominator != 250.75 {
		t.Errorf("shares: %v %v", e.ShareNumerator, e.ShareDenominator)
	}

	e = parseLok(t, "W1#Janusz Kowalski##EXT001#ul. Łąkowa#1#1#00-001#Kraków#janusz@example.com###50.5#250\n")[0]
	if e.Owner != "Janusz Kowalski" || e.Address != "ul. Łąkowa" || e.City != "Kraków" {
		t.Errorf("polish: %+v", e)
	}

	if got := parseLok(t, "W1#Jan#EXT001\n"); len(got) != 0 {
		t.Errorf("too few fields: %+v", got)
	}

	e = parseLok(t, "W1#Jan Kowalski###ul. Testowa#1#1#00-001#Warszawa#jan@example.com###\n")[0]
	if e.ExternalApartmentID != "" || e.ShareNumerator != 0 || e.ShareDenominator != 0 {
		t.Errorf("defaults: %+v", e)
	}
}

func TestParseApartmentsHashInOwnerName(t *testing.T) {
	e := parseLok(t, "W1#Jan#Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com###50.5#250\n")[0]
	if e.Owner != "Jan#Kowalski" || e.ExternalOwnerID != "W1" || e.ExternalApartmentID != "EXT001" || e.Email != "jan@example.com" {
		t.Errorf("one hash: %+v", e)
	}
	e = parseLok(t, "W1#Jan#Piotr#Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com###50.5#250\n")[0]
	if e.Owner != "Jan#Piotr#Kowalski" || e.ExternalApartmentID != "EXT001" || e.Address != "ul. Testowa" || e.City != "Warszawa" {
		t.Errorf("two hashes: %+v", e)
	}
}

func TestParseApartmentsValidity(t *testing.T) {
	const prefix = "W1#Jan Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com#"
	cases := []struct {
		name, line, from, to string
	}{
		{"former owner", prefix + "20250210#20250209#50.5#250", "2025-02-10T00:00:00.000Z", "2025-02-09T00:00:00.000Z"},
		{"current owner", prefix + "20250210##50.5#250", "2025-02-10T00:00:00.000Z", "<nil>"},
		{"invalid start", prefix + "2025-02-10#20250209#50.5#250", "<nil>", "2025-02-09T00:00:00.000Z"},
	}
	for _, c := range cases {
		e := parseLok(t, c.line+"\n")[0]
		if iso(e.ValidFrom) != c.from || iso(e.ValidTo) != c.to || e.ShareNumerator != 50.5 {
			t.Errorf("%s: %s %s", c.name, iso(e.ValidFrom), iso(e.ValidTo))
		}
	}
	e := parseLok(t, "W1#Jan#Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com#20250210##50.5#250\n")[0]
	if e.Owner != "Jan#Kowalski" || e.ExternalApartmentID != "EXT001" || iso(e.ValidFrom) != "2025-02-10T00:00:00.000Z" || e.ValidTo != nil {
		t.Errorf("hash and dates: %+v", e)
	}
	rows := []string{
		"W1#Jan Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com#20250210#20251231#50.5#250",
		"W2#Anna Nowak##EXT002#ul. Testowa#1#2#00-001#Warszawa#anna@example.com#20260101##60#250",
	}
	entries := parseLok(t, strings.Join(rows, "\r"))
	if len(entries) != 2 || iso(entries[0].ValidTo) != "2025-12-31T00:00:00.000Z" || iso(entries[1].ValidFrom) != "2026-01-01T00:00:00.000Z" {
		t.Errorf("CR-only: %+v", entries)
	}
}

func TestUniqueApartments(t *testing.T) {
	owner := ApartmentEntry{ExternalOwnerID: "W1", ExternalApartmentID: "EXT1", Owner: "Owner 1", IsOwner: true}
	tenant := ApartmentEntry{ExternalOwnerID: "L1", ExternalApartmentID: "EXT1", Owner: "Tenant 1"}
	second := ApartmentEntry{ExternalOwnerID: "W2", ExternalApartmentID: "EXT2", Owner: "Anna Nowak", IsOwner: true}
	secondAgain := ApartmentEntry{ExternalOwnerID: "W2", ExternalApartmentID: "EXT2", Owner: "Owner 2", IsOwner: true}

	if got := UniqueApartments([]ApartmentEntry{owner, tenant}); len(got) != 1 || got[0].ExternalOwnerID != "W1" {
		t.Errorf("owners only: %+v", got)
	}
	got := UniqueApartments([]ApartmentEntry{owner, secondAgain, second})
	if len(got) != 2 || got[0].ExternalOwnerID != "W1" || got[1] != secondAgain {
		t.Errorf("unique keeps the first: %+v", got)
	}
	if got := UniqueApartments([]ApartmentEntry{tenant}); len(got) != 0 {
		t.Errorf("no owners: %+v", got)
	}
}

func TestApartmentEntryJSON(t *testing.T) {
	e := parseLok(t, "W1#Jan##EXT#ul#1#2#00-001#City#mail#20250210##50.5#\n")[0]
	out, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"externalOwnerId":"W1","externalApartmentId":"EXT","owner":"Jan","email":"mail","address":"ul","building":"1","number":"2","postalCode":"00-001","city":"City","shareNumerator":50.5,"shareDenominator":0,"isOwner":true,"validFrom":"2025-02-10T00:00:00.000Z","validTo":null}`
	if string(out) != want {
		t.Errorf("json: %s", out)
	}
}
