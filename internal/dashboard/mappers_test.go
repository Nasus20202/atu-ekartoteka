package dashboard

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func testAssociation() hoa.HomeownersAssociation {
	header := "Nagłówek"
	when := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	return hoa.HomeownersAssociation{
		ID: "hoa-1", ExternalID: "TEST01", Name: "Wspólnota Lipowa",
		Header: &header, ApartmentsDataDate: &when,
		CreatedAt: when, UpdatedAt: when,
	}
}

func testCharge() charges.Charge {
	return charges.Charge{
		ID: "c1", Period: "202506", Description: "Woda", Unit: "m3",
		Quantity: decimal.NewFromInt(2), UnitPrice: decimal.RequireFromString("4.85"),
		TotalAmount: decimal.RequireFromString("9.70"),
		DateFrom:    time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		DateTo:      time.Date(2025, 6, 30, 0, 0, 0, 0, time.UTC),
	}
}

func TestToHoaNoticeDto(t *testing.T) {
	dto := ToHoaNoticeDto(testAssociation())
	if dto.ID != "hoa-1" || dto.Name != "Wspólnota Lipowa" || dto.Header == nil || *dto.Header != "Nagłówek" || dto.Footer != nil {
		t.Errorf("dto = %+v", dto)
	}
}

func TestToHoaFullDto(t *testing.T) {
	dto := ToHoaFullDto(testAssociation())
	if dto.ExternalID != "TEST01" || dto.ApartmentsDataDate == nil || dto.ChargesDataDate != nil || dto.NotificationsDataDate != nil {
		t.Errorf("dto = %+v", dto)
	}
	if !time.Time(dto.CreatedAt).Equal(time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)) {
		t.Errorf("createdAt not mapped: %+v", dto)
	}
}

func TestToPeriodItemDtos(t *testing.T) {
	if got := ToPeriodItemDtos(nil); len(got) != 0 {
		t.Errorf("empty: %v", got)
	}
	items := ToPeriodItemDtos([]charges.Charge{testCharge()})
	if len(items) != 1 || items[0].Period != "202506" || items[0].ID != "c1" {
		t.Errorf("items = %+v", items)
	}
}

func TestToChargesAndApartmentChargesDto(t *testing.T) {
	apartment := apartments.Apartment{ID: "apt-1", Number: "10", Address: strPtr("Testowa"), Building: strPtr("1")}
	list := []charges.Charge{testCharge()}

	overview := ToChargesApartmentDto(apartment, testAssociation(), list)
	if overview.ID != "apt-1" || overview.HomeownersAssociation.Name != "Wspólnota Lipowa" || len(overview.Charges) != 1 {
		t.Errorf("overview = %+v", overview)
	}

	detail := ToApartmentChargesDto(apartment, testAssociation(), nil)
	if detail.ID != "apt-1" || len(detail.Charges) != 0 {
		t.Errorf("detail = %+v", detail)
	}
}

func strPtr(value string) *string { return &value }

func testPayment() payments.Payment {
	when := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	return payments.Payment{
		ID: "p1", ApartmentID: "apt-1", Year: 2025, DateFrom: when, DateTo: when,
		OpeningBalance: decimal.RequireFromString("10.00"), CreatedAt: when, UpdatedAt: when,
	}
}

func TestPaymentAndUserMappers(t *testing.T) {
	payment := testPayment()
	dtos := ToPaymentDtos([]payments.Payment{payment})
	if len(dtos) != 1 || dtos[0].ID != "p1" || dtos[0].Year != 2025 || dtos[0].OpeningBalance.String() != "10" {
		t.Errorf("payment dtos = %+v", dtos)
	}
	if got := ToPaymentDtos(nil); len(got) != 0 {
		t.Errorf("empty payment dtos = %+v", got)
	}

	apartment := apartments.Apartment{ID: "apt-1", Number: "10"}
	association := testAssociation()
	notification := charges.Notification{ID: "n1", Description: "Woda"}

	overview := ToPaymentsApartmentDto(apartment, association, []payments.Payment{payment})
	if overview.ID != "apt-1" || overview.HomeownersAssociation.ID != "hoa-1" || len(overview.Payments) != 1 {
		t.Errorf("payments apartment = %+v", overview)
	}
	detail := ToPaymentApartmentDto(apartment, association)
	if detail.ID != "apt-1" || detail.HomeownersAssociation.Name != "Wspólnota Lipowa" {
		t.Errorf("payment apartment = %+v", detail)
	}

	full := ToApartmentDto(apartment, association, []charges.Notification{notification}, []payments.Payment{payment})
	if len(full.ChargeNotifications) != 1 || len(full.Payments) != 1 || full.HomeownersAssociation.ID != "hoa-1" {
		t.Errorf("apartment dto = %+v", full)
	}

	name := "Jan Kowalski"
	user := users.User{
		ID: "u1", Email: "jan@example.com", Name: &name, Role: users.RoleTenant, Status: users.StatusApproved,
		EmailVerified: true, MustChangePassword: true,
		CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	userDto := ToUserDto(user, []ApartmentDto{full})
	if userDto.ID != "u1" || userDto.Role != users.RoleTenant || !userDto.MustChangePassword || len(userDto.Apartments) != 1 {
		t.Errorf("user dto = %+v", userDto)
	}
}
