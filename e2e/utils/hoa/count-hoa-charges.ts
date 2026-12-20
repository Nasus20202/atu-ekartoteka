/**
 * Count the stored charges of an imported HOA.
 */

import * as pg from 'pg';

import { loadSql } from '../db/load-sql';

export async function countHoaCharges(hoaExternalId: string): Promise<number> {
  const dbUrl = process.env.DATABASE_URL;
  if (!dbUrl) throw new Error('DATABASE_URL is not set');

  const client = new pg.Client({ connectionString: dbUrl });
  try {
    await client.connect();
    const result = await client.query<{ count: number }>(
      loadSql('count-hoa-charges.sql'),
      [hoaExternalId]
    );
    return result.rows[0].count;
  } finally {
    await client.end();
  }
}
