import { expect, type Page } from '@playwright/test';

import { USER_NAME } from '../accounts/test-credentials';

export const TEST_HOA = 'TEST01';
// The name the statistics show for TEST_HOA (see e2e/test-data/seed/upsert-hoa.sql)
export const TEST_HOA_NAME = 'Test HOA';
export const SEEDED_APARTMENT_LABEL = 'ul. Testowa 1/1A';

const HOA_APARTMENTS_URL = /\/admin\/apartments\/[a-f0-9-]+$/;
const NAVIGATION_TIMEOUT_MS = 10000;

export function cardWithText(page: Page, text: string) {
  return page.locator('.text-card-foreground').filter({ hasText: text });
}

/**
 * The card of the seeded apartment. A spec can add a twin with the same
 * address to the HOA while others run, so the address alone is not unique.
 */
export function seededApartmentCard(page: Page) {
  return cardWithText(page, SEEDED_APARTMENT_LABEL).filter({
    hasText: USER_NAME,
  });
}

/** Opens the admin HOA list and waits for the seeded HOA. */
export async function openHoaList(page: Page) {
  await page.goto('/admin/apartments');
  await expect(page.getByText(TEST_HOA)).toBeVisible();
}

/**
 * Opens the apartments list of the seeded HOA. The URL changes before the
 * router shows the new page, so the heading of the HOA is awaited: until it is
 * there, the HOA list's own search field is still on screen and would take input.
 */
export async function openHoaApartments(page: Page) {
  await openHoaList(page);
  await cardWithText(page, TEST_HOA)
    .getByRole('button', { name: /Zobacz mieszkania/i })
    .click();
  await page.waitForURL(HOA_APARTMENTS_URL, {
    timeout: NAVIGATION_TIMEOUT_MS,
  });
  await expect(
    page.getByRole('heading', { level: 1, name: TEST_HOA_NAME })
  ).toBeVisible({ timeout: NAVIGATION_TIMEOUT_MS });
}

/** Opens the details page of the seeded apartment. */
export async function openSeededApartmentDetails(page: Page) {
  await openHoaApartments(page);
  await seededApartmentCard(page)
    .getByRole('button', { name: /Zobacz szczegóły/i })
    .click();
}

/** Searches the HOA apartments list and waits for the response. */
export async function searchApartments(page: Page, term: string) {
  await page
    .getByPlaceholder('Wyszukaj...')
    .filter({ visible: true })
    .fill(term);
  // Wait for the page to record the search in its URL, not for one specific
  // API response: a response wait can miss the request when it is answered
  // before the listener is attached, and then hangs until the test times out.
  // Callers assert the results, which retry until the list has updated.
  await Promise.all([
    page.waitForURL((url) => url.searchParams.get('search') === term),
    page.getByRole('button', { name: /Szukaj/i }).click(),
  ]);
}
