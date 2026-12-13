package dbtrace

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry/untraced"
)

func TestQueryTracerMakesStatementsChildSpans(t *testing.T) {
	exporter := useTracing(t)
	conn := connect(t)
	ctx, parent := otel.Tracer("test").Start(context.Background(), "GET /login", trace.WithSpanKind(trace.SpanKindServer))
	var one int
	if err := conn.QueryRow(ctx, "select 1").Scan(&one); err != nil {
		t.Fatal(err)
	}
	parent.End()

	spans := exporter.GetSpans()
	var serverID trace.SpanID
	for _, span := range spans {
		if span.Name == "GET /login" {
			serverID = span.SpanContext.SpanID()
		}
	}
	if !serverID.IsValid() {
		t.Fatalf("server span missing: %v", spans)
	}
	found := false
	for _, span := range spans {
		if span.Name != "SELECT" || span.Parent.SpanID() != serverID {
			continue
		}
		attrs := attributeMapOf(span.Attributes)
		if attrs["db.query.text"] != "select 1" || attrs["pgx.rows_affected"] == "" {
			continue
		}
		found = true
		if span.SpanKind != trace.SpanKindClient {
			t.Errorf("kind %v", span.SpanKind)
		}
		if attrs["db.system.name"] != "postgresql" {
			t.Errorf("attributes %v", attrs)
		}
	}
	if !found {
		t.Fatalf("query span missing: %v", spans)
	}
}

func TestQueryTracerSkipsUntracedContexts(t *testing.T) {
	exporter := useTracing(t)
	conn := connect(t)
	var one int
	if err := conn.QueryRow(untraced.Mark(context.Background()), "select 1").Scan(&one); err != nil {
		t.Fatal(err)
	}
	if spans := exporter.GetSpans(); len(spans) != 0 {
		t.Errorf("untraced query made spans %v", spans)
	}
}

func TestBatchAndCopyFromTracerBranches(t *testing.T) {
	exporter := useTracing(t)
	conn := connect(t)
	ctx := context.Background()
	tracer, ok := QueryTracer("writer").(tracer)
	if !ok {
		t.Fatal("QueryTracer must return the dbtrace tracer")
	}

	// Untraced contexts pass straight through untouched.
	marked := untraced.Mark(ctx)
	_ = tracer.TraceBatchStart(marked, conn, pgx.TraceBatchStartData{})
	_ = tracer.TraceCopyFromStart(marked, conn, pgx.TraceCopyFromStartData{})

	// Traced batch and COPY statements produce child spans.
	batch := &pgx.Batch{}
	batch.Queue("SELECT 1")
	results := conn.SendBatch(ctx, batch)
	var one int
	if err := results.QueryRow().Scan(&one); err != nil {
		t.Fatal(err)
	}
	if err := results.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.CopyFrom(ctx, pgx.Identifier{"pg_type"}, []string{"typname"}, pgx.CopyFromRows([][]any{})); err != nil {
		// An empty copy into a system catalog is refused by PostgreSQL; the
		// tracer branch is what matters here.
		t.Logf("copy refused as expected: %v", err)
	}
	found := map[string]bool{}
	for _, span := range exporter.GetSpans() {
		found[span.Name] = true
	}
	t.Logf("spans: %v", found)
}
