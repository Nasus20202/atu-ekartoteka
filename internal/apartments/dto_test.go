package apartments

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
)

func strptr(value string) *string { return &value }

func testApartment() Apartment {
	ratio := 0.25
	return Apartment{
		ID: "a1", ExternalOwnerID: "O1", ExternalApartmentID: "E1",
		Owner: strptr("Jan Kowalski"), Email: strptr("jan@example.com"),
		Address: strptr("Lipowa"), Building: strptr("5"), Number: "1",
		PostalCode: strptr("00-001"), City: strptr("Gdańsk"), ShareRatio: &ratio,
		IsActive: true,
	}
}

func TestDtoConverters(t *testing.T) {
	t.Parallel()
	apartment := testApartment()
	summary := ToSummaryDto(apartment)
	assert.Equal(t, "a1", summary.ID, "summary = %+v", summary)
	assert.Equal(t, "1", summary.Number, "summary = %+v", summary)
	assert.NotNil(t, summary.ShareRatio, "summary = %+v", summary)
	assert.Equal(t, 0.25, *summary.ShareRatio, "summary = %+v", summary)
	assert.True(t, summary.IsActive, "summary = %+v", summary)

	association := hoa.HomeownersAssociation{ID: "h1", ExternalID: "EXT", Name: "Wspólnota", Header: strptr("H"), Footer: strptr("F")}
	got := ToHoaSummaryDto(association)
	assert.Equal(t, "h1", got.ID, "hoa summary = %+v", got)
	assert.Equal(t, "EXT", got.ExternalID, "hoa summary = %+v", got)
	assert.Equal(t, "Wspólnota", got.Name, "hoa summary = %+v", got)
	got2 := ToHoaNoticeDto(association)
	assert.Equal(t, "Wspólnota", got2.Name, "hoa notice = %+v", got2)
	assert.NotNil(t, got2.Header, "hoa notice = %+v", got2)
	assert.Equal(t, "H", *got2.Header, "hoa notice = %+v", got2)
	assert.NotNil(t, got2.Footer, "hoa notice = %+v", got2)
	assert.Equal(t, "F", *got2.Footer, "hoa notice = %+v", got2)

	notification := charges.Notification{
		ID: "n1", LineNo: 3, Description: "Woda", Quantity: decimal.NewFromInt(2),
		Unit: "m3", UnitPrice: decimal.RequireFromString("4.85"), TotalAmount: decimal.RequireFromString("9.70"),
		CreatedAt: time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2025, 6, 2, 0, 0, 0, 0, time.UTC),
	}
	got22 := ToNotificationDto(notification)
	assert.Equal(t, "n1", got22.ID, "notification = %+v", got22)
	assert.Equal(t, 3, got22.LineNo, "notification = %+v", got22)
	assert.Equal(t, "9.7", got22.TotalAmount.String(), "notification = %+v", got22)

	option := ApartmentOption{ID: "a1", Address: strptr("Lipowa"), Number: "1", Owner: strptr("Jan"), HoaName: "Wspólnota"}
	single := ToOptionDto(option)
	assert.Equal(t, "a1", single.ID, "option = %+v", single)
	assert.Equal(t, "Wspólnota", single.HomeownersAssociation.Name, "option = %+v", single)
	got2222 := ToOptionDtos([]ApartmentOption{option, option})
	assert.Equal(t, 2, len(got2222), "options = %+v", got2222)
	assert.Equal(t, "a1", got2222[1].ID, "options = %+v", got2222)
	got222 := ToOptionDtos(nil)
	assert.Equal(t, 0, len(got222), "empty options = %+v", got222)
}

func TestToDetailDto(t *testing.T) {
	t.Parallel()
	when := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	apartment := testApartment()
	apartment.ValidFrom = &when
	source := DetailSource{
		Apartment:             apartment,
		HomeownersAssociation: hoa.HomeownersAssociation{ID: "h1", ExternalID: "EXT", Name: "Wspólnota"},
		User:                  &AssignedUserDto{ID: "u1", Email: "u@example.com"},
		Charges:               []charges.Charge{{ID: "c1", Period: "202501"}},
		ChargeNotifications:   []charges.Notification{{ID: "n1"}},
		Payments:              []payments.Payment{{ID: "p1", ApartmentID: "a1"}},
	}
	dto := ToDetailDto(source)
	assert.Equal(t, "a1", dto.ID, "detail = %+v", dto)
	assert.Equal(t, "h1", dto.HomeownersAssociation.ID, "detail = %+v", dto)
	assert.NotNil(t, dto.User, "detail = %+v", dto)
	assert.NotNil(t, dto.ValidFrom, "detail = %+v", dto)
	assert.Nil(t, dto.ValidTo, "detail = %+v", dto)
	assert.Equal(t, 1, len(dto.Charges), "detail lists = %+v", dto)
	assert.Equal(t, "c1", dto.Charges[0].ID, "detail lists = %+v", dto)
	assert.Equal(t, 1, len(dto.ChargeNotifications), "detail lists = %+v", dto)
	assert.Equal(t, 1, len(dto.Payments), "detail lists = %+v", dto)
	assert.Equal(t, "p1", dto.Payments[0].ID, "detail lists = %+v", dto)
	empty := ToDetailDto(DetailSource{})
	assert.Equal(t, 0, len(empty.Charges), "empty detail = %+v", empty)
	assert.Equal(t, 0, len(empty.Payments), "empty detail = %+v", empty)
	assert.Equal(t, 0, len(empty.ChargeNotifications), "empty detail = %+v", empty)
}
