package telemetry

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestSetupDisabledIsNoOp(t *testing.T) {
	shutdown, err := Setup(context.Background(), Config{Settings: Settings{}, Logger: zap.NewNop()})
	if err != nil {
		t.Fatal(err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("disabled shutdown = %v", err)
	}
	// A nil logger is tolerated on the disabled path too.
	shutdown, err = Setup(context.Background(), Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("nil-logger shutdown = %v", err)
	}
}

func TestSetupInvalidEndpointStillInitializes(t *testing.T) {
	// The OTLP exporters parse their endpoint lazily (logging the parse
	// failure), so setup succeeds and only exports fail later.
	shutdown, err := Setup(context.Background(), Config{
		Settings: Settings{ExporterEndpoint: "://not a url"},
		Logger:   zap.NewNop(),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = shutdown(ctx)
}

func TestSetupUnreachableEndpointShutsDown(t *testing.T) {
	shutdown, err := Setup(context.Background(), Config{
		Settings: Settings{ExporterEndpoint: "http://127.0.0.1:1"},
		Logger:   zap.NewNop(),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// Flushing to a dead endpoint may error; shutdown must still return.
	_ = shutdown(ctx)
}

func TestBuildResourceIgnoredAttributes(t *testing.T) {
	res := buildResource(context.Background(), "1.2.3", Settings{
		ResourceAttributes: "%bad%=%%%",
	}, zap.NewNop())
	if res == nil {
		t.Fatal("resource must still be built")
	}
	res = buildResource(context.Background(), "", Settings{
		ResourceAttributes: "k8s.namespace.name=prod,service.version=9.9.9",
	}, zap.NewNop())
	if res == nil {
		t.Fatal("resource with attributes must be built")
	}
}
