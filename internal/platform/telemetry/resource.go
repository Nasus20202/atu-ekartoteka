package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"

	"go.uber.org/zap"
)

// buildResource merges, later sources winning: the detected process, host and
// SDK attributes, OTEL_RESOURCE_ATTRIBUTES with the service version and the
// Kubernetes attributes appended, then the service name. This is the order the
// NodeSDK applied them in.
func buildResource(ctx context.Context, version string, settings Settings, logger *zap.Logger) *resource.Resource {
	detected, err := resource.New(ctx,
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithOS(),
		resource.WithProcess(),
		resource.WithService(),
	)
	if err != nil {
		logger.Debug("Resource detection incomplete", zap.Error(err))
	}

	merged := mergeResourceAttributes(settings.ResourceAttributes, buildResourceAttributes(version, settings))
	fromEnv, err := parseResourceAttributes(merged)
	if err != nil {
		// The JS detector drops the whole variable when one entry is malformed.
		logger.Debug("OTEL_RESOURCE_ATTRIBUTES ignored", zap.Error(err))
		fromEnv = nil
	}
	envAttributes := make([]attribute.KeyValue, 0, len(fromEnv))
	for _, entry := range fromEnv {
		envAttributes = append(envAttributes, attribute.String(entry.key, entry.value))
	}

	result := detected
	for _, next := range []*resource.Resource{
		resource.NewSchemaless(envAttributes...),
		resource.NewSchemaless(semconv.ServiceName(settings.serviceName())),
	} {
		if combined, mergeErr := resource.Merge(result, next); mergeErr == nil {
			result = combined
		}
	}
	return result
}
