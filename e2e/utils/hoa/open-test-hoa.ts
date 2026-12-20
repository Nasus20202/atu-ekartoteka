/**
 * Expand the test HOA card on the account management page, found by its id.
 */

import { expect, type Locator, type Page } from '@playwright/test';
import * as pg from 'pg';

import { loadSql } from '../db/load-sql';
import { TEST_HOA } from './admin-apartments';

async function findTestHoaId(): Promise<string> {
  const dbUrl = process.env.DATABASE_URL;
  if (!dbUrl) throw new Error('DATABASE_URL is not set');

  const client = new pg.Client({ connectionString: dbUrl });
  try {
    await client.connect();
    const result = await client.query<{ id: string }>(
      loadSql('select-hoa-id-by-external-id.sql'),
      [TEST_HOA]
    );
    const hoa = result.rows[0];
    if (!hoa)
      throw new Error(`HOA ${TEST_HOA} not found, run global seed first`);
    return hoa.id;
  } finally {
    await client.end();
  }
}

/** The HOA list loads more HOAs as the sentinel scrolls into view, so keep scrolling until the card is rendered. */
async function revealCard(page: Page, card: Locator): Promise<void> {
  const sentinel = page.getByTestId('infinite-scroll-sentinel');
  await expect(async () => {
    if ((await card.count()) > 0) return;

    // The list may still be loading and the sentinel may never appear, so retry
    // the whole check instead of blocking until the test times out.
    if ((await sentinel.count()) === 0)
      throw new Error('HOA card not loaded yet');

    // Jump to the page bottom instead of scrolling the sentinel into view: the
    // element scroll can be smooth and stop short, so the next page is not requested.
    await page.evaluate(() =>
      window.scrollTo(0, document.documentElement.scrollHeight)
    );
    throw new Error('HOA card not loaded yet');
  }).toPass();
}

export async function openTestHoaCard(page: Page): Promise<void> {
  const card = page.getByTestId(`hoa-card-${await findTestHoaId()}`);
  await revealCard(page, card);
  await card.click();
}
