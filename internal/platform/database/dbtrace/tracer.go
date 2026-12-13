// Package dbtrace instruments the PostgreSQL pools for OpenTelemetry: the
// otelpgx tracer makes a CLIENT span per statement and records
// db.client.operation.duration, and RegisterPoolMetrics observes the pool
// sizes. It uses the global providers, so it can be installed before
// telemetry.Setup.
package dbtrace

import (
	"context"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry/untraced"
)

// ScopeName is the instrumentation scope of the pool metrics.
const ScopeName = "github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtrace"

// QueryTracer returns the pgx tracer for one pool, installed on every
// connection of that pool with the pool name on its spans and metrics.
// Contexts marked untraced pass through without a span.
func QueryTracer(poolName string) pgx.QueryTracer {
	poolAttr := attribute.String(attrPoolName, poolName)
	return tracer{Tracer: otelpgx.NewTracer(
		otelpgx.WithSpanNameCtxFunc(spanName),
		otelpgx.WithMetricOperationName(otelpgx.SQLOperationName),
		otelpgx.WithTracerAttributes(poolAttr),
		otelpgx.WithMeterAttributes(poolAttr),
	)}
}

type tracer struct {
	*otelpgx.Tracer
}

func (t tracer) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if untraced.Is(ctx) {
		return ctx
	}
	return t.Tracer.TraceQueryStart(ctx, conn, data)
}

func (t tracer) TracePrepareStart(ctx context.Context, conn *pgx.Conn, data pgx.TracePrepareStartData) context.Context {
	if untraced.Is(ctx) {
		return ctx
	}
	return t.Tracer.TracePrepareStart(ctx, conn, data)
}

func (t tracer) TraceBatchStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceBatchStartData) context.Context {
	if untraced.Is(ctx) {
		return ctx
	}
	return t.Tracer.TraceBatchStart(ctx, conn, data)
}

func (t tracer) TraceCopyFromStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceCopyFromStartData) context.Context {
	if untraced.Is(ctx) {
		return ctx
	}
	return t.Tracer.TraceCopyFromStart(ctx, conn, data)
}

func (t tracer) TraceAcquireStart(ctx context.Context, pool *pgxpool.Pool, data pgxpool.TraceAcquireStartData) context.Context {
	if untraced.Is(ctx) {
		return ctx
	}
	return t.Tracer.TraceAcquireStart(ctx, pool, data)
}
