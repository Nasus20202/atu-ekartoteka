package telemetry

import "os"

// The Go runtime instrumentation reports GC cycles and GC pause durations
// only when they are listed in this variable. The dashboard's GC panel needs
// them, so they are enabled unless the operator set the variable.
const (
	runtimeOptInVariable = "OTEL_GO_X_RUNTIME_METRICS_OPTIN"
	runtimeOptInMetrics  = "go.memory.gc.cycles,go.memory.gc.pause.duration"
)

func enableRuntimeOptIns() {
	if _, set := os.LookupEnv(runtimeOptInVariable); !set {
		_ = os.Setenv(runtimeOptInVariable, runtimeOptInMetrics)
	}
}
