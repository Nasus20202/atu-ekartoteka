// Package store holds the SQL of the application settings.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/settings"
)

// Settings runs the settings queries. Display reads use the replica like
// every other display read (other visitors may see a save a few seconds
// late; the admin who saved reads the writer through read-your-writes).
// Update merges from a writer read.
type Settings struct {
	db *database.DB
}

// NewSettings creates the settings store.
func NewSettings(db *database.DB) *Settings {
	return &Settings{db: db}
}

// TenantHistoryYearsBack returns how many previous years tenants see; the
// query yields the default when no settings row was ever saved.
func (s *Settings) TenantHistoryYearsBack(ctx context.Context) (int, error) {
	years, err := New(s.db.Reader(ctx)).FindTenantHistoryYearsBack(ctx)
	return int(years), err
}

// All returns every setting; a missing row yields the defaults.
func (s *Settings) All(ctx context.Context) (settings.All, error) {
	return all(ctx, New(s.db.Reader(ctx)))
}

func all(ctx context.Context, q *Queries) (settings.All, error) {
	row, err := q.FindAllSettings(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return settings.All{TenantHistoryYearsBack: settings.DefaultTenantHistoryYearsBack}, nil
	}
	if err != nil {
		return settings.All{}, err
	}
	return settings.All{TenantHistoryYearsBack: int(row.TenantHistoryYearsBack), PrivacyPolicy: row.PrivacyPolicy}, nil
}

// PrivacyPolicy returns the saved policy text, or nil when none is published.
// Only its column is read, so the history window never loads it.
func (s *Settings) PrivacyPolicy(ctx context.Context) (*string, error) {
	policy, err := New(s.db.Reader(ctx)).FindPrivacyPolicy(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return policy, err
}

// Update stores the set fields of the update, keeping the others, and returns
// the values that were asked for. Nothing is written when they already match.
// The read and the write run in one transaction, so a concurrent update cannot
// slip between them on another connection.
func (s *Settings) Update(ctx context.Context, values settings.Values, now time.Time) (settings.Values, error) {
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		current, err := all(ctx, queries)
		if err != nil {
			return err
		}
		merged := current
		if values.TenantHistoryYearsBack != nil {
			merged.TenantHistoryYearsBack = *values.TenantHistoryYearsBack
		}
		if values.HasPrivacyPolicy {
			merged.PrivacyPolicy = values.PrivacyPolicy
		}
		if sameSettings(current, merged) {
			return nil
		}
		_, err = queries.UpsertSettings(ctx, UpsertSettingsParams{
			YearsBack: int32(merged.TenantHistoryYearsBack), PrivacyPolicy: merged.PrivacyPolicy, Now: now, //nolint:gosec // G115: ParseYearsBack bounds the value to Min..MaxTenantHistoryYearsBack
		})
		return err
	})
	if err != nil {
		return settings.Values{}, err
	}
	return values, nil
}

func sameSettings(a, b settings.All) bool {
	if a.TenantHistoryYearsBack != b.TenantHistoryYearsBack {
		return false
	}
	if a.PrivacyPolicy == nil || b.PrivacyPolicy == nil {
		return a.PrivacyPolicy == nil && b.PrivacyPolicy == nil
	}
	return *a.PrivacyPolicy == *b.PrivacyPolicy
}
