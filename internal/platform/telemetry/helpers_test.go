package telemetry

import (
	"bytes"
	"context"
	"sort"
	"strings"
	"sync"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"fmt"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

type point struct {
	attributes map[string]string
	value      float64
}

func newReader() (*sdkmetric.ManualReader, *sdkmetric.MeterProvider) {
	reader := sdkmetric.NewManualReader()
	return reader, sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
}

func collect(t *testing.T, reader *sdkmetric.ManualReader) map[string]metricdata.Metrics {
	t.Helper()
	var data metricdata.ResourceMetrics
	err := reader.Collect(context.Background(), &data)
	require.NoError(t, err, "collect: %v", err)
	byName := map[string]metricdata.Metrics{}
	for _, scope := range data.ScopeMetrics {
		for _, m := range scope.Metrics {
			byName[m.Name] = m
		}
	}
	return byName
}

func attributeMapOf(kvs []attribute.KeyValue) map[string]string {
	out := make(map[string]string, len(kvs))
	for _, kv := range kvs {
		out[string(kv.Key)] = kv.Value.AsString()
	}
	return out
}

func attributeMap(set attribute.Set) map[string]string {
	out := map[string]string{}
	for _, kv := range set.ToSlice() {
		out[string(kv.Key)] = kv.Value.String()
	}
	return out
}

// points returns the data points of a sum or gauge, sorted by attributes.
func points(t *testing.T, reader *sdkmetric.ManualReader, name string) []point {
	t.Helper()
	m, ok := collect(t, reader)[name]
	if !ok {
		return nil
	}
	var out []point
	switch data := m.Data.(type) {
	case metricdata.Sum[float64]:
		for _, dp := range data.DataPoints {
			out = append(out, point{attributeMap(dp.Attributes), dp.Value})
		}
	case metricdata.Gauge[float64]:
		for _, dp := range data.DataPoints {
			out = append(out, point{attributeMap(dp.Attributes), dp.Value})
		}
	default:
		require.Fail(t, fmt.Sprintf("%s: unexpected data %T", name, m.Data))
	}
	sort.Slice(out, func(i, j int) bool { return key(out[i].attributes) < key(out[j].attributes) })
	return out
}

func key(attributes map[string]string) string {
	parts := make([]string, 0, len(attributes))
	for k, v := range attributes {
		parts = append(parts, k+"="+v)
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

// valueOf finds the point with exactly these attributes.
func valueOf(points []point, attributes map[string]string) (float64, bool) {
	for _, p := range points {
		if key(p.attributes) == key(attributes) {
			return p.value, true
		}
	}
	return 0, false
}

// syncBuffer is a log destination that tests read while refreshers write.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) Sync() error { return nil }

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func bufferLogger() (*zap.Logger, *syncBuffer) {
	buf := &syncBuffer{}
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.Lock(buf),
		zapcore.DebugLevel,
	)
	return zap.New(core), buf
}
