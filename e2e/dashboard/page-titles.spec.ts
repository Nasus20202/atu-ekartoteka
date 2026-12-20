/**
 * Browser document titles for tenant pages. Per-apartment pages use a static
 * title, so no address appears in it.
 */

import type { Page } from '@playwright/test';

import { expect, test } from '../fixtures';
import { createUnassignedApartment } from '../utils/hoa/create-unassigned-apartment';

const CURRENT_YEAR = new Date().getFullYear();
const CHARGES_LINK = /^\/dashboard\/charges\/([^/?#]+)/;
const UNKNOWN_APARTMENT_ID = '00000000-0000-4000-8000-000000000000';
const GENERIC_CHARGES_TITLE = 'Naliczenia mieszkania | ATU Ekartoteka';
const GENERIC_PAYMENTS_TITLE = 'Wpłaty mieszkania | ATU Ekartoteka';

/** Reads the id of the signed-in user's apartment from the dashboard. */
async function openOwnedApartmentId(page: Page): Promise<string> {
  await page.goto('/dashboard');
  const href = await page
    .locator('a[href^="/dashboard/charges/"]')
    .first()
    .getAttribute('href');
  const id = href?.match(CHARGES_LINK)?.[1];
  if (!id) throw new Error('Owned apartment link not found on the dashboard');
  return id;
}

test.describe('Tenant page titles', () => {
  test('dashboard home uses the app name', async ({ userPage }) => {
    await userPage.goto('/dashboard');

    await expect(userPage).toHaveTitle('ATU Ekartoteka');
  });

  test('profile page has its own title', async ({ userPage }) => {
    await userPage.goto('/dashboard/profile');

    // The lazy route chunk may still be loading on a slow browser; the
    // heading is the visible state that proves the page arrived.
    await expect(
      userPage.getByRole('heading', { name: 'Profil' })
    ).toBeVisible();
    await expect(userPage).toHaveTitle('Profil | ATU Ekartoteka');
  });

  test('charges list and payments list have their own titles', async ({
    userPage,
  }) => {
    await userPage.goto('/dashboard/charges');
    await expect(userPage).toHaveTitle('Naliczenia | ATU Ekartoteka');

    await userPage.goto('/dashboard/payments');
    await expect(userPage).toHaveTitle('Wpłaty | ATU Ekartoteka');
  });

  test('owner charges title has no address', async ({ userPage }) => {
    const apartmentId = await openOwnedApartmentId(userPage);

    await userPage.goto(`/dashboard/charges/${apartmentId}`);

    await expect(userPage).toHaveTitle(GENERIC_CHARGES_TITLE);
  });

  test('owner payments year title has no address', async ({ userPage }) => {
    const apartmentId = await openOwnedApartmentId(userPage);

    await userPage.goto(`/dashboard/payments/${apartmentId}/${CURRENT_YEAR}`);

    await expect(userPage).toHaveTitle(GENERIC_PAYMENTS_TITLE);
  });

  test('address is not in the title of an apartment the user does not own', async ({
    userPage,
  }) => {
    const apartmentId = await createUnassignedApartment();

    await userPage.goto(`/dashboard/charges/${apartmentId}`);

    await expect(
      userPage.getByRole('heading', { name: 'Naliczenia nie znalezione' })
    ).toBeVisible();
    await expect(userPage).toHaveTitle(GENERIC_CHARGES_TITLE);
  });

  test('unknown apartment uses the generic charges title', async ({
    userPage,
  }) => {
    await userPage.goto(`/dashboard/charges/${UNKNOWN_APARTMENT_ID}`);

    await expect(userPage).toHaveTitle(GENERIC_CHARGES_TITLE);
  });

  test('invalid payment year uses the generic payments title', async ({
    userPage,
  }) => {
    const apartmentId = await openOwnedApartmentId(userPage);

    await userPage.goto(`/dashboard/payments/${apartmentId}/abc`);

    await expect(userPage).toHaveTitle(GENERIC_PAYMENTS_TITLE);
  });

  test('unknown route uses the not-found title', async ({ userPage }) => {
    await userPage.goto(`/dashboard/no-such-page-${CURRENT_YEAR}`);

    await expect(userPage).toHaveTitle(
      'Strona nie znaleziona | ATU Ekartoteka'
    );
  });
});
