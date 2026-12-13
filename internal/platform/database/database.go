// Package database owns the PostgreSQL pools: one writer and any number of
// read replicas.
//
// Routing rule: Reader is only for display reads that tolerate a few
// seconds of replica lag. Use Writer for every read that a use case writes
// after (import, settlement import, bulk assignment, registration), for
// token and one-time-code lookups (vote confirmation, email verification,
// password reset), for rate-limit and recent-attempt checks, for
// uniqueness and existence checks before an insert, for everything
// authorization-related (session account, role, status,
// mustChangePassword, ownership checks guarding a write), and for
// everything inside a transaction. After a successful mutating request the
// client is sticky to the writer for a short window (see
// httpx.StickyWriter), so Reader also returns the writer then.
package database

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

var (
	errInvalidURL = errors.New("invalid database URL")
	errNoURL      = errors.New("DATABASE_URL is not set")
)

// Querier is what a store runs SQL on: a pool or a transaction. It matches
// the DBTX interface sqlc generates.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	SendBatch(ctx context.Context, batch *pgx.Batch) pgx.BatchResults
	CopyFrom(ctx context.Context, table pgx.Identifier, columns []string, rows pgx.CopyFromSource) (int64, error)
}

// Config describes the pools to open.
type Config struct {
	URL         string
	ReplicaURLs []string
	// MaxConns sizes each pool (the primary and every replica).
	MaxConns int
	// ConnectionTimeoutMS limits the wait for a free or new connection.
	ConnectionTimeoutMS int
	// MaxReplicaLag, when positive, skips readers lagging further behind.
	MaxReplicaLag time.Duration
	// Logger receives reader-failure warnings; nil means warnings are dropped.
	Logger *zap.Logger
}

// DB gives stores a reader and a writer. Display reads use Reader unless
// the context is sticky to the writer; reads that guard a write use Writer.
type DB struct {
	writer          *pool
	readers         []*pool
	next            atomic.Uint64
	maxLag          time.Duration
	logger          *zap.Logger
	fallbacks       metric.Int64Counter
	lagRegistration metric.Registration
}

// Option changes how the pools are opened.
type Option func(*options)

type options struct {
	tracer func(poolName string) pgx.QueryTracer
}

// WithQueryTracer installs a per-pool tracer on every connection
// (telemetry), named by pool ("writer", "reader-0", ...).
func WithQueryTracer(tracer func(poolName string) pgx.QueryTracer) Option {
	return func(o *options) { o.tracer = tracer }
}

func (o *options) tracerFor(name string) pgx.QueryTracer {
	if o.tracer == nil {
		return nil
	}
	return o.tracer(name)
}

// Open creates the pools. Connections are made lazily, so the server starts
// while the database is still coming up and readiness reports it.
func Open(ctx context.Context, cfg Config, opts ...Option) (*DB, error) {
	if cfg.URL == "" {
		return nil, errNoURL
	}
	var settings options
	for _, opt := range opts {
		opt(&settings)
	}

	writer, err := openPool(ctx, cfg.URL, cfg, settings, writerPoolName)
	if err != nil {
		return nil, err
	}
	db := &DB{writer: writer, maxLag: cfg.MaxReplicaLag, logger: cfg.Logger}
	for index, replicaURL := range cfg.ReplicaURLs {
		reader, err := openPool(ctx, replicaURL, cfg, settings, readerPoolNameFor(index))
		if err != nil {
			db.Close()
			return nil, err
		}
		reader.fallback = writer
		reader.onFallback = db.readerFailed
		db.readers = append(db.readers, reader)
	}
	db.fallbacks, _ = otel.GetMeterProvider().Meter(databaseMeterScope).
		Int64Counter(readerFallbackMetric, metric.WithDescription("Reads that fell back from a replica to the writer."))
	if registration, err := db.registerLagGauge(); err == nil {
		db.lagRegistration = registration
	}
	return db, nil
}

func readerPoolNameFor(index int) string {
	return readerPoolPrefix + fmt.Sprint(index)
}

// readerFailed records a replica read failure and warns once per failure.
func (db *DB) readerFailed(ctx context.Context, poolName string, err error) {
	if db.fallbacks != nil {
		db.fallbacks.Add(ctx, 1, metric.WithAttributes(attribute.String(poolNameAttr, poolName)))
	}
	if db.logger != nil {
		logging.FromContext(ctx, db.logger).Warn("database reader unavailable, reading from the writer",
			zap.String("pool", poolName), zap.Error(err))
	}
}

func openPool(ctx context.Context, rawURL string, cfg Config, settings options, name string) (*pool, error) {
	poolConfig, err := pgxpool.ParseConfig(rawURL)
	if err != nil {
		// The driver error can quote the URL with its password.
		return nil, fmt.Errorf("parse database URL: %w", errInvalidURL)
	}
	if cfg.MaxConns > 0 {
		poolConfig.MaxConns = int32(min(cfg.MaxConns, 1<<30))
	}
	poolConfig.MinConns = 0
	poolConfig.AfterConnect = registerUTCTimestamps
	poolConfig.ConnConfig.Tracer = settings.tracerFor(name)

	inner, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	return &pool{inner: inner, acquireTimeout: msDuration(cfg.ConnectionTimeoutMS), name: name}, nil
}

// Writer is the primary database.
func (db *DB) Writer() Querier {
	return db.writer
}

// Reader is a read replica, chosen round robin, or the primary when there is
// none, when the context is sticky to the writer (read-your-writes after a
// mutation), or when every replica lags past the configured maximum.
func (db *DB) Reader(ctx context.Context) Querier {
	if len(db.readers) == 0 || StickyWriter(ctx) {
		return db.writer
	}
	start := db.next.Add(1) - 1
	for offset := range uint64(len(db.readers)) {
		reader := db.readers[(start+offset)%uint64(len(db.readers))]
		if !reader.lagExceeded(ctx, db.maxLag) {
			return reader
		}
	}
	return db.writer
}

// WriterPool exposes the primary pool to infrastructure (migrations, metrics).
func (db *DB) WriterPool() *pgxpool.Pool {
	return db.writer.inner
}

// Pools lists the primary pool and then every replica pool (pool metrics).
func (db *DB) Pools() []*pgxpool.Pool {
	pools := []*pgxpool.Pool{db.writer.inner}
	for _, reader := range db.readers {
		pools = append(pools, reader.inner)
	}
	return pools
}

// Close closes every pool.
func (db *DB) Close() {
	if db.lagRegistration != nil {
		_ = db.lagRegistration.Unregister()
	}
	db.writer.inner.Close()
	for _, reader := range db.readers {
		reader.inner.Close()
	}
}
