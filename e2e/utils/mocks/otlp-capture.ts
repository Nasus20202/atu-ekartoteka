/** Reads what the app exported over OTLP/HTTP to the mock collector. */

import type { APIRequestContext } from '@playwright/test';

import { MOCK_ENDPOINT_PATHS } from '../../config/endpoints';
import type { OtlpSignal } from '../../mocks/constants';
import {
  type CapturedLog,
  type CapturedMetric,
  type CapturedSpan,
  flattenLogs,
  flattenMetrics,
  flattenSpans,
} from '../../mocks/otlp/flatten';
import type {
  LogExport,
  MetricExport,
  TraceExport,
} from '../../mocks/otlp/types';
import { MOCK_URL } from './mock-server';

export type { CapturedLog, CapturedMetric, CapturedSpan };

async function fetchExports<T>(
  request: APIRequestContext,
  signal: OtlpSignal
): Promise<T[]> {
  const response = await request.get(
    `${MOCK_URL}${MOCK_ENDPOINT_PATHS.otlp}/captured/${signal}`
  );
  return (await response.json()) as T[];
}

export async function listSpans(
  request: APIRequestContext
): Promise<CapturedSpan[]> {
  return flattenSpans(await fetchExports<TraceExport>(request, 'traces'));
}

export async function listLogs(
  request: APIRequestContext
): Promise<CapturedLog[]> {
  return flattenLogs(await fetchExports<LogExport>(request, 'logs'));
}

export async function listMetrics(
  request: APIRequestContext
): Promise<CapturedMetric[]> {
  return flattenMetrics(await fetchExports<MetricExport>(request, 'metrics'));
}
