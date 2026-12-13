// Package store holds the SQL of the settlements.
package store

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// ListMeterReadings lists the readings of every utility period in the scope,
// narrowed and ordered by the database as the query asks.
func (s *Settlements) ListMeterReadings(ctx context.Context, userID, apartmentID string, from time.Time, query settlements.ReadingsQuery) ([]MeterReading, error) {
	sc := s.scopeOf(userID, apartmentID, from)
	rows, err := New(s.db.Reader(ctx)).ListMeterReadings(ctx, ListMeterReadingsParams{
		UserID: sc.userID, ApartmentID: sc.apartmentID, PeriodFrom: sc.from,
		Device: query.Meter, SortKey: query.Sort.Key, SortDirection: string(query.Sort.Direction),
	})
	if err != nil {
		return nil, err
	}
	readings := make([]MeterReading, len(rows))
	for i, row := range rows {
		codes := row.Codes
		if codes == nil {
			codes = []string{}
		}
		readings[i] = MeterReading{
			Reading: settlements.StoredMeterReading{
				ID: row.ID, Device: row.Device, SerialNumber: row.SerialNumber, Label: row.Label,
				Unit: row.Unit, StartDate: row.StartDate, StartValue: row.StartValue,
				EndDate: row.EndDate, EndValue: row.EndValue, Consumption: row.Consumption,
			},
			Codes: codes,
		}
	}
	return readings, nil
}

// ListMeterOptions lists every meter with a reading in the scope, by device.
func (s *Settlements) ListMeterOptions(ctx context.Context, userID, apartmentID string, from time.Time) ([]settlements.MeterOptionDTO, error) {
	sc := s.scopeOf(userID, apartmentID, from)
	rows, err := New(s.db.Reader(ctx)).ListMeterOptions(ctx, ListMeterOptionsParams{
		UserID: sc.userID, ApartmentID: sc.apartmentID, PeriodFrom: sc.from,
	})
	if err != nil {
		return nil, err
	}
	options := make([]settlements.MeterOptionDTO, len(rows))
	for i, row := range rows {
		label := row.Label
		if label == "" {
			label = row.Device
		}
		options[i] = settlements.MeterOptionDTO{Device: row.Device, Label: label}
	}
	return options, nil
}
