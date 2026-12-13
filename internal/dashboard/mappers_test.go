package dashboard

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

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
	t.Parallel()
	dto := ToHoaNoticeDto(testAssociation())
	assert.Equal(t, "hoa-1", dto.ID, "dto = %+v", dto)
	assert.Equal(t, "Wspólnota Lipowa", dto.Name, "dto = %+v", dto)
	assert.NotNil(t, dto.Header, "dto = %+v", dto)
	assert.Equal(t, "Nagłówek", *dto.Header, "dto = %+v", dto)
	assert.Nil(t, dto.Footer, "dto = %+v", dto)
}

func TestToHoaFullDto(t *testing.T) {
	t.Parallel()
	dto := ToHoaFullDto(testAssociation())
	assert.Equal(t, "TEST01", dto.ExternalID, "dto = %+v", dto)
	assert.NotNil(t, dto.ApartmentsDataDate, "dto = %+v", dto)
	assert.Nil(t, dto.ChargesDataDate, "dto = %+v", dto)
	assert.Nil(t, dto.NotificationsDataDate, "dto = %+v", dto)
	assert.True(t, time.Time(dto.CreatedAt).Equal(time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)), "createdAt not mapped: %+v", dto)
}

func TestToPeriodItemDtos(t *testing.T) {
	t.Parallel()
	got := ToPeriodItemDtos(nil)
	assert.Equal(t, 0, len(got), "empty: %v", got)
	items := ToPeriodItemDtos([]charges.Charge{testCharge()})
	assert.Equal(t, 1, len(items), "items = %+v", items)
	assert.Equal(t, "202506", items[0].Period, "items = %+v", items)
	assert.Equal(t, "c1", items[0].ID, "items = %+v", items)
}

func TestToChargesAndApartmentChargesDto(t *testing.T) {
	t.Parallel()
	apartment := apartments.Apartment{ID: "apt-1", Number: "10", Address: strPtr("Testowa"), Building: strPtr("1")}
	list := []charges.Charge{testCharge()}

	overview := ToChargesApartmentDto(apartment, testAssociation(), list)
	assert.Equal(t, "apt-1", overview.ID, "overview = %+v", overview)
	assert.Equal(t, "Wspólnota Lipowa", overview.HomeownersAssociation.Name, "overview = %+v", overview)
	assert.Equal(t, 1, len(overview.Charges), "overview = %+v", overview)

	detail := ToApartmentChargesDto(apartment, testAssociation(), nil)
	assert.Equal(t, "apt-1", detail.ID, "detail = %+v", detail)
	assert.Equal(t, 0, len(detail.Charges), "detail = %+v", detail)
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
	t.Parallel()
	payment := testPayment()
	dtos := ToPaymentDtos([]payments.Payment{payment})
	assert.Equal(t, 1, len(dtos), "payment dtos = %+v", dtos)
	assert.Equal(t, "p1", dtos[0].ID, "payment dtos = %+v", dtos)
	assert.Equal(t, 2025, dtos[0].Year, "payment dtos = %+v", dtos)
	assert.Equal(t, "10", dtos[0].OpeningBalance.String(), "payment dtos = %+v", dtos)
	got := ToPaymentDtos(nil)
	assert.Equal(t, 0, len(got), "empty payment dtos = %+v", got)

	apartment := apartments.Apartment{ID: "apt-1", Number: "10"}
	association := testAssociation()
	notification := charges.Notification{ID: "n1", Description: "Woda"}

	overview := ToPaymentsApartmentDto(apartment, association, []payments.Payment{payment})
	assert.Equal(t, "apt-1", overview.ID, "payments apartment = %+v", overview)
	assert.Equal(t, "hoa-1", overview.HomeownersAssociation.ID, "payments apartment = %+v", overview)
	assert.Equal(t, 1, len(overview.Payments), "payments apartment = %+v", overview)
	detail := ToPaymentApartmentDto(apartment, association)
	assert.Equal(t, "apt-1", detail.ID, "payment apartment = %+v", detail)
	assert.Equal(t, "Wspólnota Lipowa", detail.HomeownersAssociation.Name, "payment apartment = %+v", detail)

	full := ToApartmentDto(apartment, association, []charges.Notification{notification}, []payments.Payment{payment})
	assert.Equal(t, 1, len(full.ChargeNotifications), "apartment dto = %+v", full)
	assert.Equal(t, 1, len(full.Payments), "apartment dto = %+v", full)
	assert.Equal(t, "hoa-1", full.HomeownersAssociation.ID, "apartment dto = %+v", full)

	name := "Jan Kowalski"
	user := users.User{
		ID: "u1", Email: "jan@example.com", Name: &name, Role: users.RoleTenant, Status: users.StatusApproved,
		EmailVerified: true, MustChangePassword: true,
		CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	userDto := ToUserDto(user, []ApartmentDto{full})
	assert.Equal(t, "u1", userDto.ID, "user dto = %+v", userDto)
	assert.Equal(t, users.RoleTenant, userDto.Role, "user dto = %+v", userDto)
	assert.True(t, userDto.MustChangePassword, "user dto = %+v", userDto)
	assert.Equal(t, 1, len(userDto.Apartments), "user dto = %+v", userDto)
}
