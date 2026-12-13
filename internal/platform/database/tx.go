package database

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type txOptions struct {
	pgx  pgx.TxOptions
	wait time.Duration
}

// TxOption changes how a transaction runs.
type TxOption func(*txOptions)

// Serializable runs the transaction at the serializable isolation level.
func Serializable() TxOption {
	return func(o *txOptions) { o.pgx.IsoLevel = pgx.Serializable }
}

// WithTimeout limits the whole transaction.
func WithTimeout(limit time.Duration) TxOption {
	return func(o *txOptions) { o.wait = limit }
}

// InTx runs fn in one transaction on the primary: it commits when fn returns
// nil and rolls back on an error or a panic. Reads inside use the same
// Querier, so they see the writes.
func (db *DB) InTx(ctx context.Context, fn func(ctx context.Context, tx Querier) error, opts ...TxOption) (err error) {
	var settings txOptions
	for _, opt := range opts {
		opt(&settings)
	}
	if settings.wait > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, settings.wait)
		defer cancel()
	}

	conn, err := db.writer.acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	tx, err := conn.BeginTx(ctx, settings.pgx)
	if err != nil {
		return err
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			rollback(tx)
			panic(recovered)
		}
	}()

	if err := fn(ctx, tx); err != nil {
		rollback(tx)
		return err
	}
	return tx.Commit(ctx)
}

// rollback must run even when the request context is already canceled.
func rollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), rollbackTimeout)
	defer cancel()
	if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		_ = tx.Conn().Close(ctx)
	}
}

const rollbackTimeout = 5 * time.Second
