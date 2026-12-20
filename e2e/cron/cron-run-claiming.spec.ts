/**
 * Scheduled runs are claimed through the real database: however many replicas
 * (independent connection pools) reach the same run, exactly one executes it.
 */

import { randomUUID } from 'crypto';

import { expect, test } from '../fixtures';
import {
  countCronRuns,
  cronTool,
  deleteCronRuns,
  insertCronRun,
} from '../utils/db/cron-tool';

const REPLICAS = 20;
const SCHEDULER_REPLICAS = 3;
const OBSERVE_MS = 3500;
const MIN_RUNS = 2;
const MAX_CLAIMS_CUT_BY_STOP = 1;
const MARGIN_MS = 60_000;

test.describe('Cron run claiming', () => {
  const prefix = `e2e-${randomUUID()}`;

  test.afterAll(async () => {
    await deleteCronRuns(prefix);
  });

  test('exactly one of many replicas claims a run', async () => {
    const key = `${prefix}:claim:${new Date().toISOString()}`;

    const { claimed } = cronTool<{ claimed: boolean[] }>(
      'claim',
      key,
      REPLICAS
    );

    expect(claimed).toHaveLength(REPLICAS);
    expect(claimed.filter(Boolean)).toHaveLength(1);
    expect(await countCronRuns(key)).toBe(1);
  });

  test('a later replica cannot claim a run that was already claimed', async () => {
    const key = `${prefix}:late:${new Date().toISOString()}`;

    expect(cronTool<{ claimed: boolean[] }>('claim', key, 1).claimed).toEqual([
      true,
    ]);
    expect(cronTool<{ claimed: boolean[] }>('claim', key, 1).claimed).toEqual([
      false,
    ]);
  });

  test('replicas running every second execute each run once', async () => {
    const jobName = `${prefix}:job`;

    const { executions } = cronTool<{ executions: number }>(
      'schedule',
      jobName,
      SCHEDULER_REPLICAS,
      OBSERVE_MS
    );

    expect(executions).toBeGreaterThanOrEqual(MIN_RUNS);
    // Every execution has its own claim, so a run executed twice would leave
    // fewer claims than executions. Stopping the schedulers cancels the claim
    // in flight: it can commit and still be skipped, so one claim may be left
    // without an execution.
    const claims = await countCronRuns(`${jobName}:`);
    expect(claims).toBeGreaterThanOrEqual(executions);
    expect(claims).toBeLessThanOrEqual(executions + MAX_CLAIMS_CUT_BY_STOP);
  });

  test('winning a claim removes claims older than the retention period', async () => {
    const { retentionMs } = cronTool<{ retentionMs: number }>('retention');
    const now = Date.now();
    const oldKey = `${prefix}:old`;
    const recentKey = `${prefix}:recent`;
    const newKey = `${prefix}:new:${new Date(now).toISOString()}`;
    await insertCronRun(oldKey, new Date(now - retentionMs - MARGIN_MS));
    await insertCronRun(recentKey, new Date(now - retentionMs + MARGIN_MS));

    const { allowed } = cronTool<{ allowed: boolean }>('should-run', newKey);

    expect(allowed).toBe(true);
    expect(await countCronRuns(oldKey)).toBe(0);
    expect(await countCronRuns(recentKey)).toBe(1);
    expect(await countCronRuns(newKey)).toBe(1);
  });
});
