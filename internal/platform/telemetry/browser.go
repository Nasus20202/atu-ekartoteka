package telemetry

import (
	"bytes"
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
	endpoint string
	resource *resourcepb.Resource
	client   *http.Client
	logger   *zap.Logger
}

// NewBrowser builds the forwarder for an enabled telemetry configuration.
func NewBrowser(ctx context.Context, cfg Config) *Browser {
	settings := cfg.Settings
	settings.ServiceName = settings.serviceName() + browserServiceSuffix
	logger := cfg.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Browser{
		endpoint: settings.ExporterEndpoint,
		resource: resourceProto(buildResource(ctx, cfg.Version, settings, logger)),
		client:   &http.Client{Timeout: browserForwardTimeout},
		logger:   logger,
	}
}

// Traces receives the SPA's spans.
func (b *Browser) Traces(c *gin.Context) { b.forward(c, signalTraces, cleanBrowserTraces) }

// Logs receives the SPA's web vitals.
func (b *Browser) Logs(c *gin.Context) { b.forward(c, signalLogs, cleanBrowserLogs) }

// DiscardBrowser answers the browser endpoints when telemetry is off.
func DiscardBrowser(c *gin.Context) { c.Status(http.StatusNoContent) }

func (b *Browser) forward(c *gin.Context, signal string, clean cleaner) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, browserBodyLimit))
	if err != nil {
		httpx.WriteErrorCode(c, http.StatusRequestEntityTooLarge, "Request body too large", httpx.CodeInvalid)
		return
	}
	message, kept, err := clean(body, b.resource, time.Now())
	if err != nil {
		httpx.WriteErrorCode(c, http.StatusBadRequest, "Invalid telemetry", httpx.CodeInvalid)
		return
	}
	c.Status(http.StatusNoContent)
	if kept == 0 {
		return
	}
	payload, err := proto.Marshal(message)
	if err != nil {
		b.logger.Warn("Browser telemetry not encoded", zap.String("signal", signal), zap.Error(err))
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), browserForwardTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, signalURL(b.endpoint, signal), bytes.NewReader(payload))
	if err != nil {
		b.logger.Warn("Browser telemetry not forwarded", zap.String("signal", signal), zap.Error(err))
		return
	}
	request.Header.Set("Content-Type", protobufContentType)
	response, err := b.client.Do(request)
	if err != nil {
		b.logger.Warn("Browser telemetry not forwarded", zap.String("signal", signal), zap.Error(err))
		return
	}
	_ = response.Body.Close()
	if response.StatusCode >= http.StatusMultipleChoices {
		b.logger.Warn("Collector refused browser telemetry", zap.String("signal", signal), zap.Int("status", response.StatusCode))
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
