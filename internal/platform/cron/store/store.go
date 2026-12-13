// Package store holds the SQL of the scheduled-run claims.
package store

import "github.com/nasus20202/atu-ekartoteka/internal/platform/database"

// OnWriter returns the queries bound to the primary database: a claim is a
// write, and so is pruning.
func OnWriter(db *database.DB) *Queries {
	return New(db.Writer())
}
