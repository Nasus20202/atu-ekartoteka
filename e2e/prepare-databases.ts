/**
 * Creates and migrates both E2E databases. Playwright starts the web servers
 * before global setup, so the first server runs this before it starts and none
 * of them meets a missing or unmigrated database. Global setup runs it again,
 * which changes nothing, for runs that use already started servers.
 */

import {
  getFunctionalDatabaseUrl,
  getVisualDatabaseUrl,
} from './utils/db/database-urls';
import { ensureDatabase } from './utils/db/ensure-database';

async function prepareDatabases() {
  if (!process.env.DATABASE_URL) {
    throw new Error('DATABASE_URL not set, cannot run E2E tests');
  }

  const databaseUrl = getFunctionalDatabaseUrl(process.env.DATABASE_URL);
  await ensureDatabase(databaseUrl);
  await ensureDatabase(getVisualDatabaseUrl(databaseUrl));
}

prepareDatabases().catch((error: unknown) => {
  console.error(error);
  process.exitCode = 1;
});
