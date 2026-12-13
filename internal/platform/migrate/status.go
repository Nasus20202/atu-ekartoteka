package migrate

import (
	"context"
	"io/fs"
	"time"

	"github.com/pressly/goose/v3"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/migrations"
)

// MigrationState is one migration of the binary and whether it is applied.
type MigrationState struct {
	Name      string
	Applied   bool
	AppliedAt time.Time
}

// Report is the state of the database's migrations.
type Report struct {
	Migrations []MigrationState
}

// Status reads the state of the embedded migrations without changing the
// database.
func Status(ctx context.Context, databaseURL string) (Report, error) {
	return StatusFS(ctx, databaseURL, migrations.FS)
}

// StatusFS reads the state of the migrations of fsys.
func StatusFS(ctx context.Context, databaseURL string, fsys fs.FS) (Report, error) {
	db, err := database.OpenSQL(databaseURL)
	if err != nil {
		return Report{}, err
	}
	defer func() { _ = db.Close() }()

	var hasGoose bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('goose_db_version') IS NOT NULL`).Scan(&hasGoose); err != nil {
		return Report{}, err
	}
	if !hasGoose {
		// goose would create its table on a read; list every migration as
		// pending instead.
		provider, err := newProvider(db, fsys)
		if err != nil {
			return Report{}, err
		}
		report := Report{}
		for _, source := range provider.ListSources() {
			report.Migrations = append(report.Migrations, MigrationState{Name: nameOf(source)})
		}
		return report, nil
	}
	provider, err := newProvider(db, fsys)
	if err != nil {
		return Report{}, err
	}
	statuses, err := provider.Status(ctx)
	if err != nil {
		return Report{}, err
	}
	report := Report{}
	for _, status := range statuses {
		report.Migrations = append(report.Migrations, MigrationState{
			Name: nameOf(status.Source), Applied: status.State == goose.StateApplied, AppliedAt: status.AppliedAt,
		})
	}
	return report, nil
}
