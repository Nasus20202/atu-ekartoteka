package apartments

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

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
	apartment := testApartment()
	summary := ToSummaryDto(apartment)
	if summary.ID != "a1" || summary.Number != "1" || summary.ShareRatio == nil || *summary.ShareRatio != 0.25 || !summary.IsActive {
		t.Errorf("summary = %+v", summary)
	}

	association := hoa.HomeownersAssociation{ID: "h1", ExternalID: "EXT", Name: "Wspólnota", Header: strptr("H"), Footer: strptr("F")}
	if got := ToHoaSummaryDto(association); got.ID != "h1" || got.ExternalID != "EXT" || got.Name != "Wspólnota" {
		t.Errorf("hoa summary = %+v", got)
	}
	if got := ToHoaNoticeDto(association); got.Name != "Wspólnota" || got.Header == nil || *got.Header != "H" || got.Footer == nil || *got.Footer != "F" {
		t.Errorf("hoa notice = %+v", got)
	}

	notification := charges.Notification{
		ID: "n1", LineNo: 3, Description: "Woda", Quantity: decimal.NewFromInt(2),
		Unit: "m3", UnitPrice: decimal.RequireFromString("4.85"), TotalAmount: decimal.RequireFromString("9.70"),
		CreatedAt: time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2025, 6, 2, 0, 0, 0, 0, time.UTC),
	}
	if got := ToNotificationDto(notification); got.ID != "n1" || got.LineNo != 3 || got.TotalAmount.String() != "9.7" {
		t.Errorf("notification = %+v", got)
	}

	option := ApartmentOption{ID: "a1", Address: strptr("Lipowa"), Number: "1", Owner: strptr("Jan"), HoaName: "Wspólnota"}
	single := ToOptionDto(option)
	if single.ID != "a1" || single.HomeownersAssociation.Name != "Wspólnota" {
		t.Errorf("option = %+v", single)
	}
	if got := ToOptionDtos([]ApartmentOption{option, option}); len(got) != 2 || got[1].ID != "a1" {
		t.Errorf("options = %+v", got)
	}
	if got := ToOptionDtos(nil); len(got) != 0 {
		t.Errorf("empty options = %+v", got)
	}
}

func TestToDetailDto(t *testing.T) {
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
	if dto.ID != "a1" || dto.HomeownersAssociation.ID != "h1" || dto.User == nil || dto.ValidFrom == nil || dto.ValidTo != nil {
		t.Errorf("detail = %+v", dto)
	}
	if len(dto.Charges) != 1 || dto.Charges[0].ID != "c1" || len(dto.ChargeNotifications) != 1 || len(dto.Payments) != 1 || dto.Payments[0].ID != "p1" {
		t.Errorf("detail lists = %+v", dto)
	}
	empty := ToDetailDto(DetailSource{})
	if len(empty.Charges) != 0 || len(empty.Payments) != 0 || len(empty.ChargeNotifications) != 0 {
		t.Errorf("empty detail = %+v", empty)
	}
}
