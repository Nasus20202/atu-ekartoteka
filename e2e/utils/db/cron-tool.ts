/**
 * Claims scheduled runs through `bin/e2etool cron`, which uses the server's
 * cron runtime with one connection pool per replica, and reads the claims.
 */

import { execFileSync } from 'child_process';
import * as pg from 'pg';

import { E2E_TOOL } from '../../config/app-binary';
import { loadSql } from './load-sql';

export function cronTool<T>(...args: Array<string | number>): T {
  const output = execFileSync(E2E_TOOL, ['cron', ...args.map(String)]);
  return JSON.parse(output.toString()) as T;
}

async function withClient<T>(work: (client: pg.Client) => Promise<T>) {
  const dbUrl = process.env.DATABASE_URL;
  if (!dbUrl) throw new Error('DATABASE_URL is not set');
  const client = new pg.Client({ connectionString: dbUrl });
  await client.connect();
  try {
    return await work(client);
  } finally {
    await client.end();
  }
}

/** Claims whose key starts with the prefix (a LIKE pattern without `%`). */
export function countCronRuns(prefix: string): Promise<number> {
  return withClient(async (client) => {
    const result = await client.query<{ count: number }>(
      loadSql('count-cron-runs-like.sql'),
      [`${prefix}%`]
    );
    return result.rows[0].count;
  });
}

export function insertCronRun(key: string, claimedAt: Date): Promise<void> {
  return withClient(async (client) => {
    await client.query(loadSql('insert-cron-run.sql'), [
      key,
      claimedAt.toISOString(),
    ]);
  });
}

export function deleteCronRuns(prefix: string): Promise<void> {
  return withClient(async (client) => {
    await client.query(loadSql('delete-cron-runs-like.sql'), [`${prefix}%`]);
  });
}
