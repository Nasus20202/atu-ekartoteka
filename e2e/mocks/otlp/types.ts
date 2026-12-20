/** The OTLP/JSON shape of an export: the part the specs and the UI read. */

export interface AnyValue {
  stringValue?: string;
  intValue?: string | number;
  doubleValue?: number;
  boolValue?: boolean;
  arrayValue?: { values?: AnyValue[] };
  kvlistValue?: { values?: KeyValue[] };
}
export interface KeyValue {
  key: string;
  value?: AnyValue;
}
export interface Resource {
  resource?: { attributes?: KeyValue[] };
}
interface RawEvent {
  timeUnixNano?: string;
  name?: string;
  attributes?: KeyValue[];
}
interface RawLink {
  traceId: string;
  spanId: string;
}
interface RawSpan {
  traceId: string;
  spanId: string;
  parentSpanId?: string;
  name: string;
  kind?: number;
  startTimeUnixNano?: string;
  endTimeUnixNano?: string;
  attributes?: KeyValue[];
  events?: RawEvent[];
  links?: RawLink[];
  status?: { code?: number; message?: string };
}
export interface RawLogRecord {
  timeUnixNano?: string;
  observedTimeUnixNano?: string;
  traceId?: string;
  severityNumber?: number;
  severityText?: string;
  body?: AnyValue;
  attributes?: KeyValue[];
}
interface RawPoint {
  timeUnixNano?: string;
  attributes?: KeyValue[];
  asInt?: string | number;
  asDouble?: number;
}
interface RawHistogramPoint {
  timeUnixNano?: string;
  attributes?: KeyValue[];
  count?: string | number;
  sum?: number;
  min?: number;
  max?: number;
}
interface RawMetric {
  name: string;
  unit?: string;
  gauge?: { dataPoints: RawPoint[] };
  sum?: { dataPoints: RawPoint[] };
  histogram?: { dataPoints: RawHistogramPoint[] };
}

export interface TraceExport {
  resourceSpans?: (Resource & {
    scopeSpans?: { scope?: { name?: string }; spans?: RawSpan[] }[];
  })[];
}
export interface LogExport {
  resourceLogs?: (Resource & {
    scopeLogs?: { logRecords?: RawLogRecord[] }[];
  })[];
}
export interface MetricExport {
  resourceMetrics?: (Resource & {
    scopeMetrics?: { metrics?: RawMetric[] }[];
  })[];
}
