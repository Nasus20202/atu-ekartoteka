package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// Conn is one dedicated session, for work that depends on session state such
// as the migration advisory lock.
type Conn struct {
	*pgx.Conn
}

// Connect opens a single connection with the same URL rules as the pools.
func Connect(ctx context.Context, rawURL string) (*Conn, error) {
	if rawURL == "" {
		return nil, errNoURL
	}
	config, err := pgx.ParseConfig(rawURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", errInvalidURL)
	}
	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := registerUTCTimestamps(ctx, conn); err != nil {
		_ = conn.Close(ctx)
		return nil, err
	}
	return &Conn{conn}, nil
}

// OpenSQL opens a database/sql handle with the same URL rules as the pools,
// for libraries that need one (the migration runner).
func OpenSQL(rawURL string) (*sql.DB, error) {
	if rawURL == "" {
		return nil, errNoURL
	}
	config, err := pgx.ParseConfig(rawURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", errInvalidURL)
	}
	return stdlib.OpenDB(*config), nil
}
