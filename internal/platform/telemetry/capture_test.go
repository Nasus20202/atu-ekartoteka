package telemetry

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// A Go port of e2e/utils/mocks/otlp-capture.ts: it reads the OTLP/JSON the mock
// stores and flattens it the same way, so these checks match the specs.

type anyValueJSON struct {
	StringValue *string          `json:"stringValue"`
	IntValue    *json.RawMessage `json:"intValue"`
	DoubleValue *float64         `json:"doubleValue"`
	BoolValue   *bool            `json:"boolValue"`
}

type keyValueJSON struct {
	Key   string        `json:"key"`
	Value *anyValueJSON `json:"value"`
}

type resourceJSON struct {
	Resource struct {
		Attributes []keyValueJSON `json:"attributes"`
	} `json:"resource"`
}

type capturedSpan struct {
	scope, name, traceID, spanID, parentSpanID, serviceName string
	kind                                                    int
	attributes, resource                                    map[string]string
}

type capturedLog struct {
	body, severity, traceID, serviceName, scope string
	attributes                                  map[string]string
}

var (
	traceIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
	severityBands  = []struct {
		start int
		name  string
	}{{1, "TRACE"}, {5, "DEBUG"}, {9, "INFO"}, {13, "WARN"}, {17, "ERROR"}, {21, "FATAL"}}
)

const (
	serverSpanKind = 2
	runIDAttribute = "test.run.id"
)

// ofRun keeps the exports of one test run: the mock keeps every export it got.
func ofRun(resource resourceJSON, runID string) bool {
	return jsonAttributes(resource.Resource.Attributes)[runIDAttribute] == runID
}

func valueString(value *anyValueJSON) string {
	switch {
	case value == nil:
		return ""
	case value.StringValue != nil:
		return *value.StringValue
	case value.IntValue != nil:
		return strings.Trim(string(*value.IntValue), `"`)
	case value.DoubleValue != nil:
		return fmt.Sprint(*value.DoubleValue)
	case value.BoolValue != nil:
		return fmt.Sprint(*value.BoolValue)
	}
	return ""
}

func jsonAttributes(attributes []keyValueJSON) map[string]string {
	out := map[string]string{}
	for _, kv := range attributes {
		out[kv.Key] = valueString(kv.Value)
	}
	return out
}

func capturedSpans(t *testing.T, endpoint, runID string) []capturedSpan {
	var exports []struct {
		ResourceSpans []struct {
			resourceJSON
			ScopeSpans []struct {
				Scope struct{ Name string } `json:"scope"`
				Spans []struct {
					TraceID, SpanID, ParentSpanID, Name string
					Kind                                int
					Attributes                          []keyValueJSON
				} `json:"spans"`
			} `json:"scopeSpans"`
		} `json:"resourceSpans"`
	}
	fetchCaptured(t, endpoint, "traces", &exports)
	var out []capturedSpan
	for _, exported := range exports {
		for _, resource := range exported.ResourceSpans {
			if !ofRun(resource.resourceJSON, runID) {
				continue
			}
			resourceAttributes := jsonAttributes(resource.Resource.Attributes)
			for _, scope := range resource.ScopeSpans {
				for _, span := range scope.Spans {
					out = append(out, capturedSpan{scope.Scope.Name, span.Name, span.TraceID, span.SpanID,
						span.ParentSpanID, resourceAttributes["service.name"], span.Kind,
						jsonAttributes(span.Attributes), resourceAttributes})
				}
			}
		}
	}
	return out
}

func capturedLogs(t *testing.T, endpoint, runID string) []capturedLog {
	var exports []struct {
		ResourceLogs []struct {
			resourceJSON
			ScopeLogs []struct {
				Scope      struct{ Name string } `json:"scope"`
				LogRecords []struct {
					TraceID        string
					SeverityNumber int
					SeverityText   string
					Body           *anyValueJSON
					Attributes     []keyValueJSON
				} `json:"logRecords"`
			} `json:"scopeLogs"`
		} `json:"resourceLogs"`
	}
	fetchCaptured(t, endpoint, "logs", &exports)
	var out []capturedLog
	for _, exported := range exports {
		for _, resource := range exported.ResourceLogs {
			if !ofRun(resource.resourceJSON, runID) {
				continue
			}
			service := jsonAttributes(resource.Resource.Attributes)["service.name"]
			for _, scope := range resource.ScopeLogs {
				for _, record := range scope.LogRecords {
					severity := strings.ToUpper(record.SeverityText)
					if severity == "" {
						for _, band := range severityBands {
							if record.SeverityNumber >= band.start {
								severity = band.name
							}
						}
					}
					out = append(out, capturedLog{valueString(record.Body), severity, record.TraceID, service, scope.Scope.Name,
						jsonAttributes(record.Attributes)})
				}
			}
		}
	}
	return out
}

func capturedMetrics(t *testing.T, endpoint, runID string) map[string][]point {
	type rawPoint struct {
		Attributes []keyValueJSON   `json:"attributes"`
		AsInt      *json.RawMessage `json:"asInt"`
		AsDouble   *float64         `json:"asDouble"`
	}
	var exports []struct {
		ResourceMetrics []struct {
			resourceJSON
			ScopeMetrics []struct {
				Metrics []struct {
					Name  string
					Gauge *struct{ DataPoints []rawPoint }
					Sum   *struct{ DataPoints []rawPoint }
					// Histograms are listed by name only (count as the value).
					Histogram *struct {
						DataPoints []struct {
							Attributes []keyValueJSON `json:"attributes"`
							Count      string         `json:"count"`
						}
					}
				} `json:"metrics"`
			} `json:"scopeMetrics"`
		} `json:"resourceMetrics"`
	}
	fetchCaptured(t, endpoint, "metrics", &exports)
	out := map[string][]point{}
	for _, exported := range exports {
		for _, resource := range exported.ResourceMetrics {
			if !ofRun(resource.resourceJSON, runID) {
				continue
			}
			for _, scope := range resource.ScopeMetrics {
				for _, m := range scope.Metrics {
					var raw []rawPoint
					if m.Gauge != nil {
						raw = m.Gauge.DataPoints
					} else if m.Sum != nil {
						raw = m.Sum.DataPoints
					}
					if m.Histogram != nil {
						for _, p := range m.Histogram.DataPoints {
							var count float64
							_, _ = fmt.Sscan(p.Count, &count)
							out[m.Name] = append(out[m.Name], point{jsonAttributes(p.Attributes), count})
						}
					}
					for _, p := range raw {
						var value float64
						if p.AsInt != nil {
							_, _ = fmt.Sscan(strings.Trim(string(*p.AsInt), `"`), &value)
						} else if p.AsDouble != nil {
							value = *p.AsDouble
						}
						out[m.Name] = append(out[m.Name], point{jsonAttributes(p.Attributes), value})
					}
				}
			}
		}
	}
	return out
}

// hasPoint is hasMetricPoint from e2e/utils/mocks/otlp.ts.
func hasPoint(metrics map[string][]point, name string, attributes map[string]string) bool {
	for _, p := range metrics[name] {
		if p.value < 1 {
			continue
		}
		matches := true
		for k, v := range attributes {
			if p.attributes[k] != v {
				matches = false
			}
		}
		if matches {
			return true
		}
	}
	return false
}
