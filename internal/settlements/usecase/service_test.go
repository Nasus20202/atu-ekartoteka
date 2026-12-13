package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

var now = time.Date(2026, 3, 15, 10, 0, 0, 0, time.Local)

type fakeUsers struct {
	user *users.User
	err  error
}

func (f fakeUsers) FindByID(context.Context, string) (*users.User, error) { return f.user, f.err }

type fakeSettings struct {
	yearsBack int
	err       error
}

func (f fakeSettings) TenantHistoryYearsBack(context.Context) (int, error) { return f.yearsBack, f.err }

type fakeApartments struct {
	options []apartments.ApartmentOption
	err     error
}

func (f fakeApartments) ListUserApartmentOptions(context.Context, string) ([]apartments.ApartmentOption, error) {
	return f.options, f.err
}

type fakeSettlements struct {
	utilityPeriods    []settlements.PeriodDTO
	annualPeriods     []settlements.PeriodDTO
	utility           *settlementsstore.UtilitySettlement
	annual            *settlementsstore.AnnualSettlement
	readings          []settlementsstore.MeterReading
	meters            []settlements.MeterOptionDTO
	from              time.Time
	utilityID         string
	annualID          string
	query             settlements.ReadingsQuery
	utilityPeriodsErr error
	annualPeriodsErr  error
	readingsErr       error
	metersErr         error
	findUtilityErr    error
	findAnnualErr     error
}

func (f *fakeSettlements) ListUtilityPeriods(_ context.Context, _, _ string, from time.Time) ([]settlements.PeriodDTO, error) {
	f.from = from
	return f.utilityPeriods, f.utilityPeriodsErr
}
func (f *fakeSettlements) ListAnnualPeriods(context.Context, string, string, time.Time) ([]settlements.PeriodDTO, error) {
	return f.annualPeriods, f.annualPeriodsErr
}
func (f *fakeSettlements) FindUtilitySettlement(_ context.Context, _, _, id string, _ time.Time) (*settlementsstore.UtilitySettlement, error) {
	f.utilityID = id
	return f.utility, f.findUtilityErr
}
func (f *fakeSettlements) FindAnnualSettlement(_ context.Context, _, _, id string, _ time.Time) (*settlementsstore.AnnualSettlement, error) {
	f.annualID = id
	return f.annual, f.findAnnualErr
}
func (f *fakeSettlements) ListMeterReadings(_ context.Context, _, _ string, _ time.Time, query settlements.ReadingsQuery) ([]settlementsstore.MeterReading, error) {
	f.query = query
	return f.readings, f.readingsErr
}
func (f *fakeSettlements) ListMeterOptions(context.Context, string, string, time.Time) ([]settlements.MeterOptionDTO, error) {
	return f.meters, f.metersErr
}

func approvedUser() *users.User {
	return &users.User{ID: "u1", Email: "a@example.com", Role: users.RoleTenant, Status: users.StatusApproved}
}

func option(id, number string) apartments.ApartmentOption {
	address := "Lipowa"
	owner := "Jan Kowalski"
	return apartments.ApartmentOption{ID: id, Address: &address, Number: number, Owner: &owner, HoaName: "HOA One"}
}

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func day(s string) time.Time { return settlements.IsoToDate(s) }

func storedUtility() *settlementsstore.UtilitySettlement {
	return &settlementsstore.UtilitySettlement{
		Settlement: settlements.StoredSettlement{
			ID: "u1", PeriodFrom: day("2025-01-01"), PeriodTo: day("2025-06-30"),
			IssuedOn: day("2025-07-10"), PrintedOwner: "Jan Kowalski", SourceFileName: "media.pdf",
			TotalAmount: dec("100.5000"),
		},
		Lines: []settlements.StoredLine{
			{ID: "l1", Kind: settlements.LineAdvance, Description: "Zaliczka CW", DateFrom: day("2025-01-01"),
				DateTo: day("2025-06-30"), Quantity: dec("10"), UnitPrice: dec("5"), Amount: dec("50")},
		},
		Readings: []settlements.StoredMeterReading{
			{ID: "m1", Device: "CW 01", SerialNumber: "s1", Label: "CW 01", Unit: "m3",
				StartDate: day("2025-01-01"), StartValue: dec("100"), EndDate: day("2025-06-30"),
				EndValue: dec("110"), Consumption: dec("10")},
		},
		CodeSums: []settlements.CodeSums{
			{Code: "CW", Consumption: dec("10"), AdvanceQuantity: dec("10"), Difference: dec("0"), Amount: dec("50")},
		},
		KindSums: settlements.KindSums{AdvanceAmount: dec("50")},
	}
}

func storedAnnual() *settlementsstore.AnnualSettlement {
	return &settlementsstore.AnnualSettlement{
		Settlement: settlements.StoredSettlement{
			ID: "r1", PeriodFrom: day("2025-01-01"), PeriodTo: day("2025-12-31"),
			IssuedOn: day("2026-01-10"), PrintedOwner: "Jan Kowalski", SourceFileName: "roczne.pdf",
			TotalAmount: dec("200"),
		},
		Items: []settlements.StoredAnnualItem{
			{ID: "i1", Title: "ROZLICZENIE", BasisDescription: "Wyrównanie zaliczek CW",
				PeriodFrom: day("2025-01-01"), PeriodTo: day("2025-12-31"),
				CommunityAmount: dec("1000"), FlatBasis: dec("10"), CommunityBasis: dec("100"),
				Coefficient: dec("0.1"), Amount: dec("20")},
		},
	}
}

func newService(user *users.User, apts fakeApartments, st *fakeSettlements) *Service {
	return &Service{
		Users: fakeUsers{user: user}, Settings: fakeSettings{yearsBack: 2},
		Apartments: apts, Settlements: st,
	}
}

func happyStore() *fakeSettlements {
	return &fakeSettlements{
		utilityPeriods: []settlements.PeriodDTO{{ID: "u1", PeriodFrom: "2025-01-01", PeriodTo: "2025-06-30"}},
		annualPeriods:  []settlements.PeriodDTO{{ID: "r1", PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}},
		utility:        storedUtility(),
		annual:         storedAnnual(),
		readings: []settlementsstore.MeterReading{
			{Reading: storedUtility().Readings[0], Codes: []string{"CW"}},
		},
		meters: []settlements.MeterOptionDTO{{Device: "CW 01", Label: "CW 01"}},
	}
}

func TestDefaultApartment(t *testing.T) {
	t.Parallel()
	apts := fakeApartments{options: []apartments.ApartmentOption{option("a1", "1"), option("a2", "2")}}
	s := newService(approvedUser(), apts, happyStore())
	result := s.DefaultApartment(context.Background(), "u1")
	require.True(t, result.OK, "result = %+v, want first option a1", result)
	require.NotNil(t, result.Data.ApartmentID, "result = %+v, want first option a1", result)
	require.Equal(t, "a1", *result.Data.ApartmentID, "result = %+v, want first option a1", result)

	s = newService(approvedUser(), fakeApartments{}, happyStore())
	result = s.DefaultApartment(context.Background(), "u1")
	require.True(t, result.OK, "no apartments: result = %+v, want null id", result)
	require.Nil(t, result.Data.ApartmentID, "no apartments: result = %+v, want null id", result)

	pending := &users.User{ID: "u1", Role: users.RoleTenant, Status: users.StatusPending}
	for name, user := range map[string]*users.User{"pending": pending, "missing": nil} {
		s = newService(user, apts, happyStore())
		result = s.DefaultApartment(context.Background(), "u1")
		assert.False(t, result.OK, "%s: result = %+v, want forbidden", name, result)
		assert.Equal(t, CodeForbidden, result.Code, "%s: result = %+v, want forbidden", name, result)
	}
}

func TestApartmentSettlements(t *testing.T) {
	t.Parallel()
	apts := fakeApartments{options: []apartments.ApartmentOption{option("a1", "1"), option("a2", "2")}}
	st := happyStore()
	s := newService(approvedUser(), apts, st)
	meter := "CW 01"
	selection := settlements.Selection{Readings: settlements.ToReadingsQuery(&meter, strp("consumption"), strp("asc"))}
	result := s.ApartmentSettlements(context.Background(), "u1", "a1", selection, now)
	require.True(t, result.OK, "result = %+v", result)
	data := result.Data
	assert.Equal(t, 2, len(data.Apartments), "options = %+v apartment = %+v", data.Apartments, data.Apartment)
	assert.Equal(t, "a1", data.Apartment.ID, "options = %+v apartment = %+v", data.Apartments, data.Apartment)
	assert.Equal(t, "HOA One", data.Apartment.HomeownersAssociation.Name, "options = %+v apartment = %+v", data.Apartments, data.Apartment)
	assert.Equal(t, "u1", st.utilityID, "selected = %q %q, want newest u1 r1", st.utilityID, st.annualID)
	assert.Equal(t, "r1", st.annualID, "selected = %q %q, want newest u1 r1", st.utilityID, st.annualID)
	assert.True(t, st.from.Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)), "from = %v, want 2024-01-01 UTC", st.from)
	assert.NotNil(t, data.Data.Utility, "utility = %+v, want tenant origin null and total 100.5", data.Data.Utility)
	assert.Nil(t, data.Data.Utility.Origin, "utility = %+v, want tenant origin null and total 100.5", data.Data.Utility)
	assert.Equal(t, "100.5", data.Data.Utility.TotalAmount, "utility = %+v, want tenant origin null and total 100.5", data.Data.Utility)
	assert.NotNil(t, data.Data.Annual, "annual = %+v", data.Data.Annual)
	assert.Nil(t, data.Data.Annual.Origin, "annual = %+v", data.Data.Annual)
	assert.Equal(t, 1, len(data.Data.Annual.Items), "annual = %+v", data.Data.Annual)
	assert.Equal(t, "Ciepła woda", data.Data.Annual.Items[0].Name, "annual = %+v", data.Data.Annual)
	assert.Equal(t, 1, len(data.Data.Readings), "readings = %+v", data.Data.Readings)
	assert.NotNil(t, data.Data.Readings[0].UtilityName, "readings = %+v", data.Data.Readings)
	assert.Equal(t, "Ciepła woda", *data.Data.Readings[0].UtilityName, "readings = %+v", data.Data.Readings)
	assert.NotNil(t, data.Data.ReadingsQuery.Meter, "readingsQuery = %+v", data.Data.ReadingsQuery)
	assert.Equal(t, "CW 01", *data.Data.ReadingsQuery.Meter, "readingsQuery = %+v", data.Data.ReadingsQuery)
	assert.Equal(t, "consumption", data.Data.ReadingsQuery.Sort.Key, "readingsQuery = %+v", data.Data.ReadingsQuery)
	assert.Equal(t, "asc", string(data.Data.ReadingsQuery.Sort.Direction), "readingsQuery = %+v", data.Data.ReadingsQuery)
	assert.NotNil(t, st.query.Meter, "store query = %+v", st.query)
	assert.Equal(t, "consumption", st.query.Sort.Key, "store query = %+v", st.query)
}

func TestApartmentSettlementsNotFound(t *testing.T) {
	t.Parallel()
	apts := fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}

	// A foreign apartment is not found and nothing of it is read.
	st := happyStore()
	s := newService(approvedUser(), apts, st)
	result := s.ApartmentSettlements(context.Background(), "u1", "foreign", settlements.Selection{Readings: settlements.AllReadings}, now)
	assert.False(t, result.OK, "foreign: result = %+v, want not-found", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "foreign: result = %+v, want not-found", result)
	assert.True(t, st.from.IsZero(), "foreign apartment was read, from = %v", st.from)

	// A selected record outside the scope is not found.
	st = happyStore()
	st.utility = nil
	s = newService(approvedUser(), apts, st)
	result = s.ApartmentSettlements(context.Background(), "u1", "a1",
		settlements.Selection{UtilityID: strp("gone"), Readings: settlements.AllReadings}, now)
	assert.False(t, result.OK, "out of scope: result = %+v, want not-found", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "out of scope: result = %+v, want not-found", result)

	pending := &users.User{ID: "u1", Role: users.RoleTenant, Status: users.StatusPending}
	s = newService(pending, apts, happyStore())
	result = s.ApartmentSettlements(context.Background(), "u1", "a1", settlements.Selection{Readings: settlements.AllReadings}, now)
	assert.False(t, result.OK, "pending: result = %+v, want forbidden", result)
	assert.Equal(t, CodeForbidden, result.Code, "pending: result = %+v, want forbidden", result)
}

func TestApartmentSettlementsEmpty(t *testing.T) {
	t.Parallel()
	apts := fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}
	st := &fakeSettlements{
		utilityPeriods: []settlements.PeriodDTO{}, annualPeriods: []settlements.PeriodDTO{},
		readings: []settlementsstore.MeterReading{}, meters: []settlements.MeterOptionDTO{},
	}
	s := newService(approvedUser(), apts, st)
	result := s.ApartmentSettlements(context.Background(), "u1", "a1", settlements.Selection{Readings: settlements.AllReadings}, now)
	require.True(t, result.OK, "result = %+v", result)
	data := result.Data.Data
	assert.Nil(t, data.Utility, "data = %+v, want null records and empty non-nil lists", data)
	assert.Nil(t, data.Annual, "data = %+v, want null records and empty non-nil lists", data)
	assert.NotNil(t, data.UtilityPeriods, "data = %+v, want null records and empty non-nil lists", data)
	assert.NotNil(t, data.Readings, "data = %+v, want null records and empty non-nil lists", data)
	assert.NotNil(t, data.ReadingMeters, "data = %+v, want null records and empty non-nil lists", data)
}

func strp(v string) *string { return &v }
