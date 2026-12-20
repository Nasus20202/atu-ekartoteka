/**
 * Seeded rows are inserted on the primary, but the app reads tenant and
 * admin lists from the streaming replica (1s apply delay in the compose
 * stack). A spec that seeds and immediately opens the page can cache a
 * pre-seed list for the whole query staleTime, so seed helpers wait until
 * the replica can see their row before returning.
 */

import * as pg from 'pg';

import { getReplicaDatabaseUrl } from './database-urls';
import { loadSql } from './load-sql';

const REPLICA_TIMEOUT_MS = 15_000;
const REPLICA_POLL_MS = 100;

function sourceUrl(sourceDatabaseUrl?: string): string {
  const dbUrl = sourceDatabaseUrl ?? process.env.DATABASE_URL;
  if (!dbUrl) throw new Error('DATABASE_URL is not set');
  return dbUrl;
}

async function pollReplica(
  dbUrl: string,
  description: string,
  done: (client: pg.Client) => Promise<boolean>
): Promise<void> {
  const client = new pg.Client({
    connectionString: getReplicaDatabaseUrl(dbUrl),
  });
  await client.connect();
  try {
    const deadline = Date.now() + REPLICA_TIMEOUT_MS;
    for (;;) {
      if (await done(client)) return;
      if (Date.now() > deadline) {
        throw new Error(
          `Timed out waiting for the replica to show ${description}`
        );
      }
      await new Promise((resolve) => setTimeout(resolve, REPLICA_POLL_MS));
    }
  } finally {
    await client.end();
  }
}

/** Polls the replica until `probe` (a count query) reports at least one row. */
export async function waitForReplicaVisible(
  description: string,
  probe: string,
  params: unknown[],
  sourceDatabaseUrl?: string
): Promise<void> {
  await pollReplica(sourceUrl(sourceDatabaseUrl), description, async (c) => {
    const result = await c.query<{ count: number }>(probe, params);
    return Number(result.rows[0]?.count ?? 0) > 0;
  });
}

/**
 * Waits until the replica has replayed everything the primary has written so
 * far, for seeds and deletions that leave no single row to probe for.
 */
export async function waitForReplicaCatchUp(
  sourceDatabaseUrl?: string
): Promise<void> {
  const dbUrl = sourceUrl(sourceDatabaseUrl);
  const primary = new pg.Client({ connectionString: dbUrl });
  await primary.connect();
  let lsn: string;
  try {
    const result = await primary.query<{ lsn: string }>(
      loadSql('select-current-wal-lsn.sql')
    );
    lsn = result.rows[0].lsn;
  } finally {
    await primary.end();
  }
  await pollReplica(dbUrl, `the primary's writes up to ${lsn}`, async (c) => {
    const result = await c.query<{ caught: boolean }>(
      loadSql('select-replica-caught-up.sql'),
      [lsn]
    );
    return result.rows[0]?.caught === true;
  });
}
