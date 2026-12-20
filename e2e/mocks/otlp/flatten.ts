/**
 * Flattens OTLP/JSON exports into spans, log records and metrics. The specs
 * and the telemetry page both read telemetry through these functions.
 */

import type {
  AnyValue,
  KeyValue,
  LogExport,
  MetricExport,
  RawLogRecord,
  Resource,
  TraceExport,
} from './types';

const SERVICE_NAME_KEY = 'service.name';
const NANOS_PER_MICRO = 1000n;
const MICROS_PER_MILLI = 1000;
const STATUS_ERROR = 2;

// OTLP severity numbers come in bands of four, starting at TRACE = 1
const SEVERITY_BANDS: [number, string][] = [
  [1, 'TRACE'],
  [5, 'DEBUG'],
  [9, 'INFO'],
  [13, 'WARN'],
  [17, 'ERROR'],
  [21, 'FATAL'],
];

type Attributes = Record<string, string>;

export interface CapturedSpan {
  /** Name of the instrumentation that created the span, e.g. `go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin` */
  scope: string;
  name: string;
  traceId: string;
  spanId: string;
  parentSpanId: string;
  kind: number;
  serviceName: string;
  attributes: Attributes;
  startMs: number;
  endMs: number;
  isError: boolean;
  statusMessage: string;
  events: { name: string; timeMs: number; attributes: Attributes }[];
  links: { traceId: string; spanId: string }[];
}
export interface CapturedLog {
  body: string;
  severity: string;
  traceId: string;
  serviceName: string;
  attributes: Attributes;
  timeMs: number;
}
export interface CapturedMetric {
  name: string;
  unit: string;
  serviceName: string;
  /** Gauge and sum points */
  points: { attributes: Attributes; value: number; timeMs: number }[];
  histograms: {
    attributes: Attributes;
    count: number;
    sum?: number;
    min?: number;
    max?: number;
    timeMs: number;
  }[];
}

function severityName(record: RawLogRecord): string {
  if (record.severityText) return record.severityText.toUpperCase();
  const number = record.severityNumber ?? 0;
  const band = SEVERITY_BANDS.filter(([start]) => number >= start).pop();
  return band?.[1] ?? '';
}

/** Keeps microseconds: epoch nanoseconds do not fit a JS number exactly. */
function toMillis(nanos: string | undefined): number {
  return Number(BigInt(nanos ?? 0) / NANOS_PER_MICRO) / MICROS_PER_MILLI;
}

function attributeValue(value: AnyValue | undefined): string {
  if (value?.arrayValue) {
    return (value.arrayValue.values ?? []).map(attributeValue).join(', ');
  }
  if (value?.kvlistValue) {
    return JSON.stringify(attributeMap(value.kvlistValue.values));
  }
  return String(
    value?.stringValue ??
      value?.intValue ??
      value?.doubleValue ??
      value?.boolValue ??
      ''
  );
}

function attributeMap(attributes: KeyValue[] = []): Attributes {
  return Object.fromEntries(
    attributes.map(({ key, value }) => [key, attributeValue(value)])
  );
}

function serviceNameOf({ resource }: Resource): string {
  return attributeMap(resource?.attributes)[SERVICE_NAME_KEY] ?? '';
}

export function flattenSpans(exports: readonly TraceExport[]): CapturedSpan[] {
  const resources = exports.flatMap((body) => body.resourceSpans ?? []);
  return resources.flatMap((resource) => {
    const serviceName = serviceNameOf(resource);
    return (resource.scopeSpans ?? []).flatMap(({ scope, spans = [] }) =>
      spans.map((span) => ({
        name: span.name,
        traceId: span.traceId,
        spanId: span.spanId,
        parentSpanId: span.parentSpanId ?? '',
        kind: span.kind ?? 0,
        scope: scope?.name ?? '',
        serviceName,
        attributes: attributeMap(span.attributes),
        startMs: toMillis(span.startTimeUnixNano),
        endMs: toMillis(span.endTimeUnixNano),
        isError: span.status?.code === STATUS_ERROR,
        statusMessage: span.status?.message ?? '',
        events: (span.events ?? []).map((event) => ({
          name: event.name ?? '',
          timeMs: toMillis(event.timeUnixNano),
          attributes: attributeMap(event.attributes),
        })),
        links: (span.links ?? []).map(({ traceId, spanId }) => ({
          traceId,
          spanId,
        })),
      }))
    );
  });
}

export function flattenLogs(exports: readonly LogExport[]): CapturedLog[] {
  const resources = exports.flatMap((body) => body.resourceLogs ?? []);
  return resources.flatMap((resource) => {
    const serviceName = serviceNameOf(resource);
    return (resource.scopeLogs ?? []).flatMap(({ logRecords = [] }) =>
      logRecords.map((record) => ({
        body: attributeValue(record.body),
        severity: severityName(record),
        traceId: record.traceId ?? '',
        serviceName,
        attributes: attributeMap(record.attributes),
        timeMs: toMillis(record.timeUnixNano ?? record.observedTimeUnixNano),
      }))
    );
  });
}

export function flattenMetrics(
  exports: readonly MetricExport[]
): CapturedMetric[] {
  const resources = exports.flatMap((body) => body.resourceMetrics ?? []);
  return resources.flatMap((resource) => {
    const serviceName = serviceNameOf(resource);
    return (resource.scopeMetrics ?? []).flatMap(({ metrics = [] }) =>
      metrics.map((metric) => ({
        name: metric.name,
        unit: metric.unit ?? '',
        serviceName,
        points:
          (metric.gauge ?? metric.sum)?.dataPoints.map((point) => ({
            attributes: attributeMap(point.attributes),
            value: Number(point.asInt ?? point.asDouble ?? 0),
            timeMs: toMillis(point.timeUnixNano),
          })) ?? [],
        histograms: (metric.histogram?.dataPoints ?? []).map((point) => ({
          attributes: attributeMap(point.attributes),
          count: Number(point.count ?? 0),
          sum: point.sum,
          min: point.min,
          max: point.max,
          timeMs: toMillis(point.timeUnixNano),
        })),
      }))
    );
  });
}
