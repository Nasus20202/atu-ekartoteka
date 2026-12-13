// Package store holds the SQL of the platform endpoints.
package store

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// Reads runs the platform's read queries, each on the next read replica.
type Reads struct {
	db *database.DB
}

// NewReads creates the read queries of the platform endpoints.
func NewReads(db *database.DB) *Reads {
	return &Reads{db: db}
}

// AdminExists reports whether any admin account exists, whatever its status.
func (r *Reads) AdminExists(ctx context.Context) (bool, error) {
	return New(r.db.Writer()).AdminExists(ctx)
}
