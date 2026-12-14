// Package telemetry exports traces, metrics and logs over OTLP, over gRPC or
// HTTP/protobuf, with the environment-based resource configuration.
package telemetry

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultServiceName = "atu-ekartoteka"

	attrK8sNamespaceName = "k8s.namespace.name"
	attrK8sPodName       = "k8s.pod.name"
	attrServiceVersion   = "service.version"

	defaultMetricExportInterval = 60 * time.Second
	maxMetricExportTimeout      = 30 * time.Second

	resourceAttributeMaxLength = 255
)

// Settings are the OpenTelemetry variables, as config.OTel reads them.
type Settings struct {
	// ExporterEndpoint is OTEL_EXPORTER_ENDPOINT; empty disables telemetry.
	ExporterEndpoint string
	// Protocol is OTEL_EXPORTER_OTLP_PROTOCOL: grpc, or http/protobuf (default).
	Protocol string
	// ServiceName is OTEL_SERVICE_NAME (default atu-ekartoteka).
	ServiceName string
	// MetricExportInterval is OTEL_METRIC_EXPORT_INTERVAL in milliseconds.
	MetricExportInterval string
	// ResourceAttributes is OTEL_RESOURCE_ATTRIBUTES.
	ResourceAttributes string
	// K8sNamespace and K8sPodName are K8S_NAMESPACE and K8S_POD_NAME.
	K8sNamespace string
	K8sPodName   string
}

// Enabled reports whether telemetry is configured: OTEL_EXPORTER_ENDPOINT is
// set and not empty.
func (s Settings) Enabled() bool {
	return s.ExporterEndpoint != ""
}

func (s Settings) serviceName() string {
	if s.ServiceName != "" {
		return s.ServiceName
	}
	return defaultServiceName
}

const (
	protocolHTTPProtobuf = "http/protobuf"
	protocolGRPC         = "grpc"
)

// usesGRPC reports whether OTEL_EXPORTER_OTLP_PROTOCOL selects OTLP/gRPC. An
// empty value is the default, OTLP/HTTP with protobuf. The second result is
// false for any other value, which the caller reports before it falls back to
// the default.
func usesGRPC(protocol string) (useGRPC, valid bool) {
	switch protocol {
	case "", protocolHTTPProtobuf:
		return false, true
	case protocolGRPC:
		return true, true
	}
	return false, false
}

func protocolName(useGRPC bool) string {
	if useGRPC {
		return protocolGRPC
	}
	return protocolHTTPProtobuf
}

// signalURL joins the endpoint and the signal path as plain strings, the way
// `${endpoint}/v1/traces` did. Only the HTTP exporters use it; gRPC takes the
// endpoint as it is.
func signalURL(endpoint, signal string) string {
	return endpoint + "/v1/" + signal
}

// metricExportOptions reads the push interval from OTEL_METRIC_EXPORT_INTERVAL
// (a positive integer of milliseconds). The timeout never exceeds it.
func metricExportOptions(requestedMS string) (interval, timeout time.Duration) {
	interval = defaultMetricExportInterval
	if requested, err := strconv.ParseInt(requestedMS, 10, 64); err == nil && requested > 0 {
		interval = time.Duration(requested) * time.Millisecond
	}
	return interval, min(interval, maxMetricExportTimeout)
}

type keyValue struct{ key, value string }

// buildResourceAttributes returns the service version and, when set, the
// Kubernetes namespace and pod name, in that order.
func buildResourceAttributes(version string, settings Settings) []keyValue {
	attributes := []keyValue{{attrServiceVersion, version}}
	if settings.K8sNamespace != "" {
		attributes = append(attributes, keyValue{attrK8sNamespaceName, settings.K8sNamespace})
	}
	if settings.K8sPodName != "" {
		attributes = append(attributes, keyValue{attrK8sPodName, settings.K8sPodName})
	}
	return attributes
}

// mergeResourceAttributes appends attributes to an OTEL_RESOURCE_ATTRIBUTES
// value, so the appended ones win over a key that is already there. Keys and
// values are percent-encoded, so a value with "," or "=" (a pod name, a
// version) cannot make the parser drop the whole variable.
func mergeResourceAttributes(existing string, attributes []keyValue) string {
	parts := make([]string, 0, len(attributes)+1)
	if existing != "" {
		parts = append(parts, existing)
	}
	for _, attribute := range attributes {
		parts = append(parts, encodeResourceComponent(attribute.key)+"="+encodeResourceComponent(attribute.value))
	}
	return strings.Join(parts, ",")
}

// encodeResourceComponent escapes like encodeURIComponent; the parser decodes
// with the matching rules.
func encodeResourceComponent(text string) string {
	return strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
}

var errResourceAttributes = errors.New("invalid OTEL_RESOURCE_ATTRIBUTES")

// parseResourceAttributes ports the OpenTelemetry JS environment detector: one
// malformed entry rejects the whole value.
func parseResourceAttributes(raw string) ([]keyValue, error) {
	var attributes []keyValue
	for _, entry := range strings.Split(raw, ",") {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		pair := strings.Split(entry, "=")
		if len(pair) != 2 {
			return nil, fmt.Errorf("%w: %q is not key=value", errResourceAttributes, entry)
		}
		rawKey, rawValue := strings.TrimSpace(pair[0]), strings.TrimSpace(pair[1])
		if rawKey == "" {
			return nil, fmt.Errorf("%w: empty key in %q", errResourceAttributes, entry)
		}
		key, keyErr := url.PathUnescape(rawKey)
		value, valueErr := url.PathUnescape(rawValue)
		if keyErr != nil || valueErr != nil {
			return nil, fmt.Errorf("%w: cannot decode %q", errResourceAttributes, entry)
		}
		if len([]rune(key)) > resourceAttributeMaxLength || len([]rune(value)) > resourceAttributeMaxLength {
			return nil, fmt.Errorf("%w: %q is too long", errResourceAttributes, entry)
		}
		attributes = append(attributes, keyValue{key, value})
	}
	return attributes, nil
}
