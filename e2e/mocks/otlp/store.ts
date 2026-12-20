import { BoundedStore } from '../bounded-store';
import type { LogExport, MetricExport, TraceExport } from './types';

/** OTLP/HTTP export bodies received so far, per signal. */
export const otlpStores = {
  traces: new BoundedStore<TraceExport>(),
  metrics: new BoundedStore<MetricExport>(),
  logs: new BoundedStore<LogExport>(),
};
