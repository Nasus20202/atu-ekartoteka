package parse

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseLok(t *testing.T, text string) []ApartmentEntry {
	t.Helper()
	entries, err := Apartments(encode(t, text))
	require.NoError(t, err, "Apartments: %v", err)
	return entries
}

func TestParseApartments(t *testing.T) {
	t.Parallel()
	entries := parseLok(t, "W1#Jan Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com##50.5#250\n")
	require.Equal(t, 1, len(entries), "13-field row: %d entries", len(entries))

	e := parseLok(t, "W1#Jan Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com###50.5#250\n")[0]
	want := ApartmentEntry{ExternalOwnerID: "W1", ExternalApartmentID: "EXT001", Owner: "Jan Kowalski", Email: "jan@example.com",
		Address: "ul. Testowa", Building: "1", Number: "1", PostalCode: "00-001", City: "Warszawa",
		ShareNumerator: 50.5, ShareDenominator: 250, IsOwner: true}
	assert.Equal(t, want, e, "fields: %+v", e)

	owners := parseLok(t, "W1#Owner#owner@example.com#EXT001#Address#1#1#00-001#City####50#250\nL1#Tenant#tenant@example.com#EXT001#Address#1#1#00-001#City####50#250\n")
	assert.Equal(t, 2, len(owners), "owner detection: %+v", owners)
	assert.True(t, owners[0].IsOwner, "owner detection: %+v", owners)
	assert.False(t, owners[1].IsOwner, "owner detection: %+v", owners)

	e = parseLok(t, "W1#Owner##EXT001#Address#1#1#00-001#City#owner@example.com###50.5#250.75\n")[0]
	assert.Equal(t, 50.5, e.ShareNumerator, "shares: %v %v", e.ShareNumerator, e.ShareDenominator)
	assert.Equal(t, 250.75, e.ShareDenominator, "shares: %v %v", e.ShareNumerator, e.ShareDenominator)

	e = parseLok(t, "W1#Janusz Kowalski##EXT001#ul. Łąkowa#1#1#00-001#Kraków#janusz@example.com###50.5#250\n")[0]
	assert.Equal(t, "Janusz Kowalski", e.Owner, "polish: %+v", e)
	assert.Equal(t, "ul. Łąkowa", e.Address, "polish: %+v", e)
	assert.Equal(t, "Kraków", e.City, "polish: %+v", e)

	got := parseLok(t, "W1#Jan#EXT001\n")
	assert.Equal(t, 0, len(got), "too few fields: %+v", got)

	e = parseLok(t, "W1#Jan Kowalski###ul. Testowa#1#1#00-001#Warszawa#jan@example.com###\n")[0]
	assert.Equal(t, "", e.ExternalApartmentID, "defaults: %+v", e)
	assert.Equal(t, float64(0), e.ShareNumerator, "defaults: %+v", e)
	assert.Equal(t, float64(0), e.ShareDenominator, "defaults: %+v", e)
}

func TestParseApartmentsHashInOwnerName(t *testing.T) {
	t.Parallel()
	e := parseLok(t, "W1#Jan#Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com###50.5#250\n")[0]
	assert.Equal(t, "Jan#Kowalski", e.Owner, "one hash: %+v", e)
	assert.Equal(t, "W1", e.ExternalOwnerID, "one hash: %+v", e)
	assert.Equal(t, "EXT001", e.ExternalApartmentID, "one hash: %+v", e)
	assert.Equal(t, "jan@example.com", e.Email, "one hash: %+v", e)
	e = parseLok(t, "W1#Jan#Piotr#Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com###50.5#250\n")[0]
	assert.Equal(t, "Jan#Piotr#Kowalski", e.Owner, "two hashes: %+v", e)
	assert.Equal(t, "EXT001", e.ExternalApartmentID, "two hashes: %+v", e)
	assert.Equal(t, "ul. Testowa", e.Address, "two hashes: %+v", e)
	assert.Equal(t, "Warszawa", e.City, "two hashes: %+v", e)
}

func TestParseApartmentsValidity(t *testing.T) {
	t.Parallel()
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
		assert.Equal(t, c.from, iso(e.ValidFrom), "%s: %s %s", c.name, iso(e.ValidFrom), iso(e.ValidTo))
		assert.Equal(t, c.to, iso(e.ValidTo), "%s: %s %s", c.name, iso(e.ValidFrom), iso(e.ValidTo))
		assert.Equal(t, 50.5, e.ShareNumerator, "%s: %s %s", c.name, iso(e.ValidFrom), iso(e.ValidTo))
	}
	e := parseLok(t, "W1#Jan#Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com#20250210##50.5#250\n")[0]
	assert.Equal(t, "Jan#Kowalski", e.Owner, "hash and dates: %+v", e)
	assert.Equal(t, "EXT001", e.ExternalApartmentID, "hash and dates: %+v", e)
	assert.Equal(t, "2025-02-10T00:00:00.000Z", iso(e.ValidFrom), "hash and dates: %+v", e)
	assert.Nil(t, e.ValidTo, "hash and dates: %+v", e)
	rows := []string{
		"W1#Jan Kowalski##EXT001#ul. Testowa#1#1#00-001#Warszawa#jan@example.com#20250210#20251231#50.5#250",
		"W2#Anna Nowak##EXT002#ul. Testowa#1#2#00-001#Warszawa#anna@example.com#20260101##60#250",
	}
	entries := parseLok(t, strings.Join(rows, "\r"))
	assert.Equal(t, 2, len(entries), "CR-only: %+v", entries)
	assert.Equal(t, "2025-12-31T00:00:00.000Z", iso(entries[0].ValidTo), "CR-only: %+v", entries)
	assert.Equal(t, "2026-01-01T00:00:00.000Z", iso(entries[1].ValidFrom), "CR-only: %+v", entries)
}

func TestUniqueApartments(t *testing.T) {
	t.Parallel()
	owner := ApartmentEntry{ExternalOwnerID: "W1", ExternalApartmentID: "EXT1", Owner: "Owner 1", IsOwner: true}
	tenant := ApartmentEntry{ExternalOwnerID: "L1", ExternalApartmentID: "EXT1", Owner: "Tenant 1"}
	second := ApartmentEntry{ExternalOwnerID: "W2", ExternalApartmentID: "EXT2", Owner: "Anna Nowak", IsOwner: true}
	secondAgain := ApartmentEntry{ExternalOwnerID: "W2", ExternalApartmentID: "EXT2", Owner: "Owner 2", IsOwner: true}

	got := UniqueApartments([]ApartmentEntry{owner, tenant})
	assert.Equal(t, 1, len(got), "owners only: %+v", got)
	assert.Equal(t, "W1", got[0].ExternalOwnerID, "owners only: %+v", got)
	got = UniqueApartments([]ApartmentEntry{owner, secondAgain, second})
	assert.Equal(t, 2, len(got), "unique keeps the first: %+v", got)
	assert.Equal(t, "W1", got[0].ExternalOwnerID, "unique keeps the first: %+v", got)
	assert.Equal(t, secondAgain, got[1], "unique keeps the first: %+v", got)
	got = UniqueApartments([]ApartmentEntry{tenant})
	assert.Equal(t, 0, len(got), "no owners: %+v", got)
}

func TestApartmentEntryJSON(t *testing.T) {
	t.Parallel()
	e := parseLok(t, "W1#Jan##EXT#ul#1#2#00-001#City#mail#20250210##50.5#\n")[0]
	out, err := json.Marshal(e)
	require.NoError(t, err)
	want := `{"externalOwnerId":"W1","externalApartmentId":"EXT","owner":"Jan","email":"mail","address":"ul","building":"1","number":"2","postalCode":"00-001","city":"City","shareNumerator":50.5,"shareDenominator":0,"isOwner":true,"validFrom":"2025-02-10T00:00:00.000Z","validTo":null}`
	assert.Equal(t, want, string(out), "json: %s", out)
}
