/** Shapes the captured telemetry for the telemetry page. */

import {
  type CapturedLog,
  type CapturedMetric,
  type CapturedSpan,
  flattenLogs,
  flattenMetrics,
  flattenSpans,
} from './flatten';
import type { LogExport, MetricExport, TraceExport } from './types';

const MAX_TRACES = 200;
const MAX_LOGS = 500;
const MAX_POINTS = 300;

export interface TraceView {
  traceId: string;
  name: string;
  serviceNames: string[];
  startMs: number;
  durationMs: number;
  errorCount: number;
  /** Depth first, so a child follows its parent */
  spans: (CapturedSpan & { depth: number })[];
}

export interface SeriesView {
  key: string;
  serviceName: string;
  attributes: Record<string, string>;
  /** Oldest first; a histogram point is the average of its samples */
  points: { timeMs: number; value: number }[];
  /** The latest totals of a histogram */
  histogram?: { count: number; min?: number; max?: number };
}

export interface MetricView {
  name: string;
  unit: string;
  series: SeriesView[];
}

function groupBy<T>(items: T[], keyOf: (item: T) => string): Map<string, T[]> {
  const groups = new Map<string, T[]>();
  for (const item of items) {
    const group = groups.get(keyOf(item));
    if (group) group.push(item);
    else groups.set(keyOf(item), [item]);
  }
  return groups;
}

function orderSpans(spans: CapturedSpan[]): TraceView['spans'] {
  const ids = new Set(spans.map((span) => span.spanId));
  const sorted = [...spans].sort((a, b) => a.startMs - b.startMs);
  // A span whose parent was not captured is shown as a root
  const children = groupBy(sorted, ({ parentSpanId }) =>
    ids.has(parentSpanId) ? parentSpanId : ''
  );
  const walk = (parentId: string, depth: number): TraceView['spans'] =>
    (children.get(parentId) ?? []).flatMap((span) => [
      { ...span, depth },
      ...walk(span.spanId, depth + 1),
    ]);
  return walk('', 0);
}

function toTrace([traceId, captured]: [string, CapturedSpan[]]): TraceView {
  const spans = orderSpans(captured);
  const startMs = Math.min(...captured.map((span) => span.startMs));
  const endMs = Math.max(...captured.map((span) => span.endMs));
  return {
    traceId,
    name: spans[0]?.name ?? '',
    serviceNames: [...new Set(captured.map((span) => span.serviceName))],
    startMs,
    durationMs: endMs - startMs,
    errorCount: captured.filter((span) => span.isError).length,
    spans,
  };
}

/** Newest first. */
export function viewTraces(exports: readonly TraceExport[]): TraceView[] {
  return [...groupBy(flattenSpans(exports), (span) => span.traceId)]
    .map(toTrace)
    .sort((a, b) => b.startMs - a.startMs)
    .slice(0, MAX_TRACES);
}

export type LogView = CapturedLog & { id: string };

/** Newest first. */
export function viewLogs(exports: readonly LogExport[]): LogView[] {
  const repeats = new Map<string, number>();
  return flattenLogs(exports)
    .map((log) => {
      const key = `${log.timeMs}-${log.traceId}-${log.body}`;
      const repeat = repeats.get(key) ?? 0;
      repeats.set(key, repeat + 1);
      return { ...log, id: `${key}-${repeat}` };
    })
    .sort((a, b) => b.timeMs - a.timeMs)
    .slice(0, MAX_LOGS);
}

/** The points of a metric, whether it is a number or a histogram. */
function metricPoints({ points, histograms }: CapturedMetric) {
  return [
    ...points.map((point) => ({ ...point, histogram: undefined })),
    ...histograms.map(({ attributes, timeMs, count, sum = 0, min, max }) => ({
      attributes,
      timeMs,
      value: count ? sum / count : 0,
      histogram: { count, min, max },
    })),
  ];
}

function toSeries(captured: CapturedMetric[]): SeriesView[] {
  const byKey = new Map<string, SeriesView>();
  for (const metric of captured) {
    const { serviceName } = metric;
    for (const point of metricPoints(metric)) {
      const { attributes, timeMs, value, histogram } = point;
      const key = JSON.stringify([
        serviceName,
        Object.entries(attributes).sort(),
      ]);
      const series: SeriesView = byKey.get(key) ?? {
        key,
        serviceName,
        attributes,
        points: [],
      };
      series.points.push({ timeMs, value });
      series.histogram = histogram;
      byKey.set(key, series);
    }
  }
  return [...byKey.values()]
    .map((series) => ({ ...series, points: series.points.slice(-MAX_POINTS) }))
    .sort((a, b) => a.key.localeCompare(b.key));
}

/** Every metric with the history of each of its series, by name. */
export function viewMetrics(exports: readonly MetricExport[]): MetricView[] {
  return [...groupBy(flattenMetrics(exports), (metric) => metric.name)]
    .map(([name, captured]) => ({
      name,
      unit: captured[0].unit,
      series: toSeries(captured),
    }))
    .sort((a, b) => a.name.localeCompare(b.name));
}
