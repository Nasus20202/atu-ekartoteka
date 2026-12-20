/**
 * Global teardown for E2E tests.
 * Runs once after all tests to clean up the functional and visual databases.
 */

import dotenv from 'dotenv';
import { fileURLToPath } from 'url';

import { cleanTestData } from './utils/db/clean-test-data';
import {
  getFunctionalDatabaseUrl,
  getVisualDatabaseUrl,
} from './utils/db/database-urls';

// Load environment variables
dotenv.config({ path: fileURLToPath(new URL('../.env', import.meta.url)) });

async function globalTeardown() {
  if (!process.env.DATABASE_URL) {
    console.log('DATABASE_URL not set, skipping cleanup');
    return;
  }

  const databaseUrl = getFunctionalDatabaseUrl(process.env.DATABASE_URL);

  console.log('Cleaning up test data...');
  await cleanTestData(databaseUrl);
  await cleanTestData(getVisualDatabaseUrl(databaseUrl));

  console.log('Cleanup complete');
}

export default globalTeardown;
