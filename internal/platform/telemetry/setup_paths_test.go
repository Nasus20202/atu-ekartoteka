package telemetry

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
)

func TestSetupDisabledIsNoOp(t *testing.T) {
	t.Parallel()
	shutdown, err := Setup(context.Background(), Config{Settings: Settings{}, Logger: zap.NewNop()})
	require.NoError(t, err)
	err = shutdown(context.Background())
	assert.NoError(t, err, "disabled shutdown = %v", err)
	// A nil logger is tolerated on the disabled path too.
	shutdown, err = Setup(context.Background(), Config{})
	require.NoError(t, err)
	err = shutdown(context.Background())
	assert.NoError(t, err, "nil-logger shutdown = %v", err)
}

func TestSetupInvalidEndpointStillInitializes(t *testing.T) {
	t.Parallel()
	// The OTLP exporters parse their endpoint lazily (logging the parse
	// failure), so setup succeeds and only exports fail later.
	shutdown, err := Setup(context.Background(), Config{
		Settings: Settings{ExporterEndpoint: "://not a url"},
		Logger:   zap.NewNop(),
	})
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = shutdown(ctx)
}

func TestSetupUnreachableEndpointShutsDown(t *testing.T) {
	t.Parallel()
	shutdown, err := Setup(context.Background(), Config{
		Settings: Settings{ExporterEndpoint: "http://127.0.0.1:1"},
		Logger:   zap.NewNop(),
	})
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Flushing to a dead endpoint may error; shutdown must still return.
	_ = shutdown(ctx)
}

func TestBuildResourceIgnoredAttributes(t *testing.T) {
	t.Parallel()
	res := buildResource(context.Background(), "1.2.3", Settings{
		ResourceAttributes: "%bad%=%%%",
	}, zap.NewNop())
	require.NotNil(t, res, "resource must still be built")
	res = buildResource(context.Background(), "", Settings{
		ResourceAttributes: "k8s.namespace.name=prod,service.version=9.9.9",
	}, zap.NewNop())
	require.NotNil(t, res, "resource with attributes must be built")
}
