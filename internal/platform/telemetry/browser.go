package telemetry

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	"go.uber.org/zap"

	"google.golang.org/protobuf/proto"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// invalidTelemetryMessage answers a telemetry body that the cleaner refuses.
const invalidTelemetryMessage = "Invalid telemetry"

// Paths the SPA posts its OTLP/HTTP protobuf telemetry to.
const (
	BrowserTracesPath = "/api/telemetry/traces"
	BrowserLogsPath   = "/api/telemetry/logs"
)

const (
	browserBodyLimit      = 256 << 10
	browserMaxRecords     = 512
	browserTextLimit      = 256
	browserServiceSuffix  = "-web"
	browserForwardTimeout = 10 * time.Second
	protobufContentType   = "application/x-protobuf"
	signalTraces          = "traces"
	signalLogs            = "logs"
)

// cleaner decodes a browser export and rebuilds it from validated fields
// under the server's resource, with the number of records; an export with
// an invalid record is an error.
type cleaner func(body []byte, resource *resourcepb.Resource, now time.Time) (proto.Message, int, error)

// Browser forwards the SPA's spans and web vitals to the collector after
// cutting them down to an allowlist, under the server's own resource.
type Browser struct {
	resource *resourcepb.Resource
	sender   sender
	logger   *zap.Logger
}

// NewBrowser builds the forwarder for an enabled telemetry configuration. It
// sends on the protocol of the server's exporters.
func NewBrowser(ctx context.Context, cfg Config) (*Browser, error) {
	settings := cfg.Settings
	settings.ServiceName = settings.serviceName() + browserServiceSuffix
	logger := cfg.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	useGRPC, _ := usesGRPC(settings.Protocol)
	forwarder, err := newSender(settings.ExporterEndpoint, useGRPC)
	if err != nil {
		return nil, err
	}
	return &Browser{
		resource: resourceProto(buildResource(ctx, cfg.Version, settings, logger)),
		sender:   forwarder,
		logger:   logger,
	}, nil
}

// Close releases the collector connection.
func (b *Browser) Close() error { return b.sender.close() }

// Traces receives the SPA's spans.
func (b *Browser) Traces(c *gin.Context) { b.forward(c, signalTraces, cleanBrowserTraces) }

// Logs receives the SPA's web vitals.
func (b *Browser) Logs(c *gin.Context) { b.forward(c, signalLogs, cleanBrowserLogs) }

// DiscardBrowser answers the browser endpoints when telemetry is off.
func DiscardBrowser(c *gin.Context) { c.Status(http.StatusNoContent) }

func (b *Browser) forward(c *gin.Context, signal string, clean cleaner) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, browserBodyLimit))
	if err != nil {
		httpx.WriteErrorCode(c, http.StatusRequestEntityTooLarge, httpx.RequestTooLargeMessage, httpx.CodeInvalid)
		return
	}
	message, kept, err := clean(body, b.resource, time.Now())
	if err != nil {
		httpx.WriteErrorCode(c, http.StatusBadRequest, invalidTelemetryMessage, httpx.CodeInvalid)
		return
	}
	c.Status(http.StatusNoContent)
	if kept == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), browserForwardTimeout)
	defer cancel()
	if err := b.sender.send(ctx, signal, message); err != nil {
		b.logger.Warn("Browser telemetry not forwarded", zap.String("signal", signal), zap.Error(err))
	}
}

// resourceProto converts the SDK resource to its OTLP form.
func resourceProto(res *resource.Resource) *resourcepb.Resource {
	out := &resourcepb.Resource{}
	for _, kv := range res.Attributes() {
		value := &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: kv.Value.String()}}
		switch kv.Value.Type() {
		case attribute.BOOL:
			value = &commonpb.AnyValue{Value: &commonpb.AnyValue_BoolValue{BoolValue: kv.Value.AsBool()}}
		case attribute.INT64:
			value = &commonpb.AnyValue{Value: &commonpb.AnyValue_IntValue{IntValue: kv.Value.AsInt64()}}
		case attribute.FLOAT64:
			value = &commonpb.AnyValue{Value: &commonpb.AnyValue_DoubleValue{DoubleValue: kv.Value.AsFloat64()}}
		}
		out.Attributes = append(out.Attributes, &commonpb.KeyValue{Key: string(kv.Key), Value: value})
	}
	return out
}
