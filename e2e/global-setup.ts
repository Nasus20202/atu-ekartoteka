/**
 * Global setup for E2E tests.
 * Runs once before all tests to prepare the functional and visual databases.
 */

import dotenv from 'dotenv';
import { fileURLToPath } from 'url';

import { assertAppBinaryBuilt } from './config/app-binary';
import { cleanTestData } from './utils/db/clean-test-data';
import {
  getFunctionalDatabaseUrl,
  getVisualDatabaseUrl,
} from './utils/db/database-urls';
import { ensureDatabase } from './utils/db/ensure-database';
import { seedTestData } from './utils/db/seed-test-data';
import { seedVisualTestData } from './utils/db/seed-visual-test-data';

// Load environment variables
dotenv.config({ path: fileURLToPath(new URL('../.env', import.meta.url)) });

async function globalSetup() {
  if (!process.env.DATABASE_URL) {
    throw new Error('DATABASE_URL not set, cannot run E2E tests');
  }
  // Migrations run through the binary, also when the servers run elsewhere
  assertAppBinaryBuilt();

  const databaseUrl = getFunctionalDatabaseUrl(process.env.DATABASE_URL);
  const visualDatabaseUrl = getVisualDatabaseUrl(databaseUrl);

  console.log('Preparing databases...');
  await ensureDatabase(databaseUrl);
  await ensureDatabase(visualDatabaseUrl);

  console.log('Cleaning databases...');
  await cleanTestData(databaseUrl);
  await cleanTestData(visualDatabaseUrl);

  console.log('Seeding test data...');
  await seedTestData(databaseUrl);
  await seedVisualTestData(visualDatabaseUrl);

  console.log('Databases ready for E2E tests');
}

export default globalSetup;
