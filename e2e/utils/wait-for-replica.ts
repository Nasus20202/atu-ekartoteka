/**
 * Seeded rows are inserted on the primary, but the app reads tenant and
 * admin lists from the streaming replica (1s apply delay in the compose
 * stack). A spec that seeds and immediately opens the page can cache a
 * pre-seed list for the whole query staleTime, so seed helpers wait until
 * the replica can see their row before returning.
 */

import * as pg from 'pg';

import { getReplicaDatabaseUrl } from './database-urls';

const REPLICA_TIMEOUT_MS = 15_000;
const REPLICA_POLL_MS = 100;

/** Polls the replica until `probe` (a count query) reports at least one row. */
export async function waitForReplicaVisible(
  description: string,
  probe: string,
  params: unknown[],
  sourceDatabaseUrl?: string
): Promise<void> {
  const dbUrl = sourceDatabaseUrl ?? process.env.DATABASE_URL;
  if (!dbUrl) throw new Error('DATABASE_URL is not set');
  const client = new pg.Client({
    connectionString: getReplicaDatabaseUrl(dbUrl),
  });
  await client.connect();
  try {
    const deadline = Date.now() + REPLICA_TIMEOUT_MS;
    for (;;) {
      const result = await client.query<{ count: number }>(probe, params);
      if (Number(result.rows[0]?.count ?? 0) > 0) return;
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
