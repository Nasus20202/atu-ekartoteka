package telemetry

import (
	"context"
	"net"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	collogspb "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	colmetricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/grpc"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

// grpcCollector is an in-process OTLP/gRPC collector that records the span
// names it receives and counts the log and metric exports.
type grpcCollector struct {
	endpoint string
	mu       sync.Mutex
	spans    []string
	logs     int
	metrics  int
}

type traceService struct {
	coltracepb.UnimplementedTraceServiceServer
	collector *grpcCollector
}

type logsService struct {
	collogspb.UnimplementedLogsServiceServer
	collector *grpcCollector
}

type metricsService struct {
	colmetricspb.UnimplementedMetricsServiceServer
	collector *grpcCollector
}

func startGRPCCollector(t *testing.T) *grpcCollector {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	collector := &grpcCollector{endpoint: "http://" + listener.Addr().String()}
	server := grpc.NewServer() // nosemgrep: go.grpc.security.grpc-server-insecure-connection.grpc-server-insecure-connection -- test collector on the loopback interface only
	coltracepb.RegisterTraceServiceServer(server, traceService{collector: collector})
	collogspb.RegisterLogsServiceServer(server, logsService{collector: collector})
	colmetricspb.RegisterMetricsServiceServer(server, metricsService{collector: collector})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	return collector
}

func (s traceService) Export(_ context.Context, request *coltracepb.ExportTraceServiceRequest) (*coltracepb.ExportTraceServiceResponse, error) {
	s.collector.mu.Lock()
	defer s.collector.mu.Unlock()
	for _, resourceSpans := range request.GetResourceSpans() {
		for _, scope := range resourceSpans.GetScopeSpans() {
			for _, span := range scope.GetSpans() {
				s.collector.spans = append(s.collector.spans, span.GetName())
			}
		}
	}
	return &coltracepb.ExportTraceServiceResponse{}, nil
}

func (s logsService) Export(context.Context, *collogspb.ExportLogsServiceRequest) (*collogspb.ExportLogsServiceResponse, error) {
	s.collector.mu.Lock()
	defer s.collector.mu.Unlock()
	s.collector.logs++
	return &collogspb.ExportLogsServiceResponse{}, nil
}

func (s metricsService) Export(context.Context, *colmetricspb.ExportMetricsServiceRequest) (*colmetricspb.ExportMetricsServiceResponse, error) {
	s.collector.mu.Lock()
	defer s.collector.mu.Unlock()
	s.collector.metrics++
	return &colmetricspb.ExportMetricsServiceResponse{}, nil
}

func (c *grpcCollector) spanNames() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.spans)
}

// TestExportOverGRPC runs Setup on the gRPC protocol and checks that a span
// reaches the collector on shutdown, which flushes every pipeline.
func TestExportOverGRPC(t *testing.T) {
	collector := startGRPCCollector(t)
	previousTracer, previousMeter := otel.GetTracerProvider(), otel.GetMeterProvider()
	t.Cleanup(func() {
		otel.SetTracerProvider(previousTracer)
		otel.SetMeterProvider(previousMeter)
	})
	ctx := context.Background()
	shutdown, err := Setup(ctx, Config{
		Settings: Settings{ExporterEndpoint: collector.endpoint, Protocol: protocolGRPC},
		Version:  "test",
	})
	require.NoError(t, err)

	_, span := otel.Tracer("grpc-test").Start(ctx, "grpc-export-check")
	span.End()
	logging.New("grpc-test").Info("grpc export check")
	require.NoError(t, shutdown(ctx))

	assert.Contains(t, collector.spanNames(), "grpc-export-check")
	collector.mu.Lock()
	defer collector.mu.Unlock()
	assert.Positive(t, collector.logs, "log records reach the logs service")
	assert.Positive(t, collector.metrics, "metrics reach the metrics service")
}

// TestBrowserForwardsOverGRPC sends a browser export through the server's
// handler and checks that the cleaned spans arrive on the gRPC trace service.
func TestBrowserForwardsOverGRPC(t *testing.T) {
	collector := startGRPCCollector(t)
	engine := browserEngineOver(t, Settings{ExporterEndpoint: collector.endpoint, Protocol: protocolGRPC})
	request := &coltracepb.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{
		ScopeSpans: []*tracepb.ScopeSpans{{Spans: []*tracepb.Span{pageSpan(), fetchSpan()}}},
	}}}

	require.Equal(t, http.StatusNoContent, post(engine, BrowserTracesPath, marshal(t, request)))

	assert.Contains(t, collector.spanNames(), "GET /api/charges/*")
}
