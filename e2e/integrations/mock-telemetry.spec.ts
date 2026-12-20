import { expect, test } from '@playwright/test';
import { randomBytes } from 'crypto';

import { BoundedStore, STORE_LIMIT } from '../mocks/bounded-store';
import type { MetricExport, TraceExport } from '../mocks/otlp/types';
import { viewMetrics, viewTraces } from '../mocks/otlp/view';
import { MOCK_URL } from '../utils/mocks/mock-server';

const NANOS_PER_MS = 1_000_000n;
const START_NANOS = BigInt(Date.now()) * NANOS_PER_MS;
const nanosAt = (ms: number) => String(START_NANOS + BigInt(ms) * NANOS_PER_MS);
const hexId = (bytes: number) => randomBytes(bytes).toString('hex');

/** A failed request with one query; the child is exported before its parent. */
function traceExport(traceId: string, name: string): TraceExport {
  const rootId = hexId(8);
  return {
    resourceSpans: [
      {
        scopeSpans: [
          {
            spans: [
              {
                traceId,
                spanId: hexId(8),
                parentSpanId: rootId,
                name: `query ${name}`,
                startTimeUnixNano: nanosAt(10),
                endTimeUnixNano: nanosAt(30),
                attributes: [
                  { key: 'db.system', value: { stringValue: 'postgresql' } },
                ],
              },
              {
                traceId,
                spanId: rootId,
                name,
                startTimeUnixNano: nanosAt(0),
                endTimeUnixNano: nanosAt(50),
                status: { code: 2 },
              },
            ],
          },
        ],
      },
    ],
  };
}

const gaugeExport = (
  name: string,
  value: number,
  atMs: number
): MetricExport => ({
  resourceMetrics: [
    {
      scopeMetrics: [
        {
          metrics: [
            {
              name,
              gauge: {
                dataPoints: [
                  {
                    asInt: value,
                    timeUnixNano: nanosAt(atMs),
                    attributes: [
                      { key: 'queue', value: { stringValue: 'mail' } },
                    ],
                  },
                ],
              },
            },
          ],
        },
      ],
    },
  ],
});

test.describe('Mock telemetry', () => {
  test('shows a trace with its spans and opens it from a log line', async ({
    page,
    request,
  }) => {
    // Clear all is not used here: other specs read the same store
    const traceId = hexId(16);
    const name = `GET /mock-telemetry/${traceId}`;
    await request.post(`${MOCK_URL}/otlp/v1/traces`, {
      data: traceExport(traceId, name),
    });
    await request.post(`${MOCK_URL}/otlp/v1/logs`, {
      data: {
        resourceLogs: [
          {
            scopeLogs: [
              {
                logRecords: [
                  {
                    timeUnixNano: nanosAt(20),
                    traceId,
                    severityNumber: 17,
                    body: { stringValue: `failed ${traceId}` },
                    attributes: [
                      {
                        key: 'error',
                        value: {
                          kvlistValue: {
                            values: [
                              {
                                key: 'message',
                                value: { stringValue: 'refused' },
                              },
                            ],
                          },
                        },
                      },
                    ],
                  },
                ],
              },
            ],
          },
        ],
      },
    });

    await page.goto(`${MOCK_URL}/telemetry/logs`);
    await page
      .getByRole('searchbox', { name: 'Filter telemetry' })
      .fill(traceId);
    const log = page.getByRole('list', { name: 'Logs' }).getByRole('listitem');
    await expect(log).toHaveCount(1);
    await expect(log.getByText('ERROR', { exact: true })).toBeVisible();
    await log.getByText(`failed ${traceId} refused`).click();
    await log.getByRole('link', { name: traceId }).click();

    const trace = page.getByRole('region', { name: 'Trace', exact: true });
    await expect(trace.getByRole('heading', { name })).toBeVisible();
    await trace.getByText(`query ${name}`).click();
    await expect(trace.getByText('postgresql')).toBeVisible();

    await trace.getByRole('link', { name: 'Logs of this trace' }).click();
    await expect(log).toHaveCount(1);
  });

  test('scrolling the list leaves the selected item in place', async ({
    page,
    request,
  }) => {
    const prefix = `mock.scroll.${hexId(8)}`;
    const names = Array.from({ length: 40 }, (_, i) => `${prefix}.${i + 10}`);
    for (const name of names) {
      await request.post(`${MOCK_URL}/otlp/v1/metrics`, {
        data: gaugeExport(name, 1, 0),
      });
    }

    await page.goto(`${MOCK_URL}/telemetry/metrics/${names[0]}`);
    const filter = page.getByRole('searchbox', { name: 'Filter telemetry' });
    await filter.fill(prefix);
    const heading = page.getByRole('heading', { name: names[0] });
    await expect(heading).toBeVisible();
    const before = await heading.boundingBox();

    const list = page.getByRole('region', { name: 'Metrics' });
    await list.hover();
    await page.mouse.wheel(0, 10_000);
    await expect(
      list.getByRole('link', { name: names[names.length - 1] })
    ).toBeInViewport();
    expect(await heading.boundingBox()).toEqual(before);
    await expect(filter).toBeInViewport();
  });

  test('draws the history of a metric', async ({ page, request }) => {
    const name = `mock.queue.${hexId(8)}`;
    for (const [second, value] of [3, 7].entries()) {
      await request.post(`${MOCK_URL}/otlp/v1/metrics`, {
        data: gaugeExport(name, value, second * 1000),
      });
    }

    await page.goto(`${MOCK_URL}/telemetry/metrics/${name}`);
    const metric = page.getByRole('region', { name: 'Metric', exact: true });
    await metric.getByText('mail', { exact: true }).click();
    await expect(metric.getByRole('figure')).toContainText('7 at');
    await metric
      .getByRole('img', { name: 'History of mail' })
      .press('ArrowLeft');
    await expect(metric.getByRole('figure')).toContainText('3 at');
  });
});

test.describe('Mock telemetry data', () => {
  test('a store drops its oldest items over the limit', () => {
    const store = new BoundedStore<number>();
    for (let i = 0; i <= STORE_LIMIT; i++) store.add(i);
    expect(store.list()).toHaveLength(STORE_LIMIT);
    expect(store.list()[0]).toBe(1);

    store.remove();
    expect(store.summary()).toEqual({ count: 0, revision: STORE_LIMIT + 2 });
  });

  test('keeps the history of a metric series', () => {
    const [metric] = viewMetrics([
      gaugeExport('queue', 3, 0),
      gaugeExport('queue', 7, 1000),
    ]);
    expect(metric.series).toHaveLength(1);
    expect(metric.series[0].points.map(({ value }) => value)).toEqual([3, 7]);
  });

  test('puts a child span below its parent', () => {
    const [trace] = viewTraces([traceExport(hexId(16), 'GET /x')]);
    expect(trace).toMatchObject({
      name: 'GET /x',
      durationMs: 50,
      errorCount: 1,
    });
    expect(trace.spans.map(({ name, depth }) => [name, depth])).toEqual([
      ['GET /x', 0],
      ['query GET /x', 1],
    ]);
  });
});
