package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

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
	apts := fakeApartments{options: []apartments.ApartmentOption{option("a1", "1"), option("a2", "2")}}
	s := newService(approvedUser(), apts, happyStore())
	result := s.DefaultApartment(context.Background(), "u1")
	if !result.OK || result.Data.ApartmentID == nil || *result.Data.ApartmentID != "a1" {
		t.Fatalf("result = %+v, want first option a1", result)
	}

	s = newService(approvedUser(), fakeApartments{}, happyStore())
	result = s.DefaultApartment(context.Background(), "u1")
	if !result.OK || result.Data.ApartmentID != nil {
		t.Fatalf("no apartments: result = %+v, want null id", result)
	}

	pending := &users.User{ID: "u1", Role: users.RoleTenant, Status: users.StatusPending}
	for name, user := range map[string]*users.User{"pending": pending, "missing": nil} {
		s = newService(user, apts, happyStore())
		result = s.DefaultApartment(context.Background(), "u1")
		if result.OK || result.Code != CodeForbidden {
			t.Errorf("%s: result = %+v, want forbidden", name, result)
		}
	}
}

func TestApartmentSettlements(t *testing.T) {
	apts := fakeApartments{options: []apartments.ApartmentOption{option("a1", "1"), option("a2", "2")}}
	st := happyStore()
	s := newService(approvedUser(), apts, st)
	meter := "CW 01"
	selection := settlements.Selection{Readings: settlements.ToReadingsQuery(&meter, strp("consumption"), strp("asc"))}
	result := s.ApartmentSettlements(context.Background(), "u1", "a1", selection, now)
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	data := result.Data
	if len(data.Apartments) != 2 || data.Apartment.ID != "a1" || data.Apartment.HomeownersAssociation.Name != "HOA One" {
		t.Errorf("options = %+v apartment = %+v", data.Apartments, data.Apartment)
	}
	if st.utilityID != "u1" || st.annualID != "r1" {
		t.Errorf("selected = %q %q, want newest u1 r1", st.utilityID, st.annualID)
	}
	if !st.from.Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("from = %v, want 2024-01-01 UTC", st.from)
	}
	if data.Data.Utility == nil || data.Data.Utility.Origin != nil || data.Data.Utility.TotalAmount != "100.5" {
		t.Errorf("utility = %+v, want tenant origin null and total 100.5", data.Data.Utility)
	}
	if data.Data.Annual == nil || data.Data.Annual.Origin != nil || len(data.Data.Annual.Items) != 1 ||
		data.Data.Annual.Items[0].Name != "Ciepła woda" {
		t.Errorf("annual = %+v", data.Data.Annual)
	}
	if len(data.Data.Readings) != 1 || data.Data.Readings[0].UtilityName == nil ||
		*data.Data.Readings[0].UtilityName != "Ciepła woda" {
		t.Errorf("readings = %+v", data.Data.Readings)
	}
	if data.Data.ReadingsQuery.Meter == nil || *data.Data.ReadingsQuery.Meter != "CW 01" ||
		data.Data.ReadingsQuery.Sort.Key != "consumption" || string(data.Data.ReadingsQuery.Sort.Direction) != "asc" {
		t.Errorf("readingsQuery = %+v", data.Data.ReadingsQuery)
	}
	if st.query.Meter == nil || st.query.Sort.Key != "consumption" {
		t.Errorf("store query = %+v", st.query)
	}
}

func TestApartmentSettlementsNotFound(t *testing.T) {
	apts := fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}

	// A foreign apartment is not found and nothing of it is read.
	st := happyStore()
	s := newService(approvedUser(), apts, st)
	result := s.ApartmentSettlements(context.Background(), "u1", "foreign", settlements.Selection{Readings: settlements.AllReadings}, now)
	if result.OK || result.Code != sharedusecase.CodeNotFound {
		t.Errorf("foreign: result = %+v, want not-found", result)
	}
	if !st.from.IsZero() {
		t.Errorf("foreign apartment was read, from = %v", st.from)
	}

	// A selected record outside the scope is not found.
	st = happyStore()
	st.utility = nil
	s = newService(approvedUser(), apts, st)
	result = s.ApartmentSettlements(context.Background(), "u1", "a1",
		settlements.Selection{UtilityID: strp("gone"), Readings: settlements.AllReadings}, now)
	if result.OK || result.Code != sharedusecase.CodeNotFound {
		t.Errorf("out of scope: result = %+v, want not-found", result)
	}

	pending := &users.User{ID: "u1", Role: users.RoleTenant, Status: users.StatusPending}
	s = newService(pending, apts, happyStore())
	result = s.ApartmentSettlements(context.Background(), "u1", "a1", settlements.Selection{Readings: settlements.AllReadings}, now)
	if result.OK || result.Code != CodeForbidden {
		t.Errorf("pending: result = %+v, want forbidden", result)
	}
}

func TestApartmentSettlementsEmpty(t *testing.T) {
	apts := fakeApartments{options: []apartments.ApartmentOption{option("a1", "1")}}
	st := &fakeSettlements{
		utilityPeriods: []settlements.PeriodDTO{}, annualPeriods: []settlements.PeriodDTO{},
		readings: []settlementsstore.MeterReading{}, meters: []settlements.MeterOptionDTO{},
	}
	s := newService(approvedUser(), apts, st)
	result := s.ApartmentSettlements(context.Background(), "u1", "a1", settlements.Selection{Readings: settlements.AllReadings}, now)
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	data := result.Data.Data
	if data.Utility != nil || data.Annual != nil || data.UtilityPeriods == nil || data.Readings == nil || data.ReadingMeters == nil {
		t.Errorf("data = %+v, want null records and empty non-nil lists", data)
	}
}

func strp(v string) *string { return &v }
