/**
 * Tenants see only the current year plus the configured number of previous
 * full years; admins configure it and keep seeing the full history.
 * Serial: the setting is global, so it must not change under other tests here.
 */

import type { Page } from '@playwright/test';

import { expect, login, test } from '../fixtures';
import { DEFAULT_TENANT_HISTORY_YEARS_BACK } from '../support/settings';
import { createMixedPaymentsUser } from '../utils/accounts/create-mixed-payments-user';
import { deleteUserAndApartmentsByEmail } from '../utils/accounts/delete-user-and-apartments-by-email';
import { USER_PASSWORD } from '../utils/accounts/test-credentials';

const YEARS_INPUT_LABEL = 'Liczba poprzednich lat widocznych dla mieszkańców';
const VISIBLE_OFFSET = DEFAULT_TENANT_HISTORY_YEARS_BACK;
const HIDDEN_OFFSET = DEFAULT_TENANT_HISTORY_YEARS_BACK + 1;

test.describe.configure({ mode: 'serial' });

test.describe('Tenant history window', () => {
  let seed: Awaited<ReturnType<typeof createMixedPaymentsUser>>;
  let visibleYear: number;
  let hiddenYear: number;

  test.beforeAll(async () => {
    seed = await createMixedPaymentsUser({
      yearsAgo: [VISIBLE_OFFSET, HIDDEN_OFFSET],
    });
    visibleYear = seed.year - VISIBLE_OFFSET;
    hiddenYear = seed.year - HIDDEN_OFFSET;
  });

  test.afterAll(async () => {
    await deleteUserAndApartmentsByEmail(seed.email);
  });

  async function tenantPage(page: Page) {
    await login(page, seed.email, USER_PASSWORD);
    return page;
  }

  async function setYearsBack(adminPage: Page, value: number) {
    await adminPage.goto('/admin/settings');
    await adminPage
      .getByLabel(YEARS_INPUT_LABEL)
      .filter({ visible: true })
      .fill(String(value));
    const save = adminPage
      .getByRole('button', { name: 'Zapisz' })
      .filter({ visible: true });

    if (await save.isEnabled()) {
      await save.click();
      await expect(adminPage.getByText('Zapisano ustawienia')).toBeVisible();
    }
  }

  test('tenant sees only years inside the default window', async ({
    page,
    adminPage,
  }) => {
    await setYearsBack(adminPage, DEFAULT_TENANT_HISTORY_YEARS_BACK);
    await tenantPage(page);

    await page.goto('/dashboard/payments');
    await expect(page.getByText(`Rok ${seed.year}`)).toBeVisible();
    await expect(page.getByText(`Rok ${visibleYear}`)).toBeVisible();
    await expect(
      page.getByText(`Rok ${hiddenYear}`).filter({ visible: true })
    ).toHaveCount(0);

    await page.goto(`/dashboard/payments/${seed.apartmentId}/${seed.year}`);
    await page.getByRole('button', { name: 'Rok', exact: true }).click();
    await expect(
      page.getByRole('menuitemradio', { name: `Rok ${visibleYear}` })
    ).toBeVisible();
    await expect(
      page.getByRole('menuitemradio', { name: `Rok ${hiddenYear}` })
    ).toHaveCount(0);
    await page.keyboard.press('Escape');

    await page.goto(`/dashboard/payments/${seed.apartmentId}/${hiddenYear}`);
    await expect(
      page.getByRole('heading', { name: 'Wpłaty nie znalezione' })
    ).toBeVisible();

    await page.goto(`/dashboard/charges/${seed.apartmentId}`);
    await expect(
      page.getByRole('button', { name: String(visibleYear) })
    ).toBeVisible();
    await expect(
      page.getByRole('button', { name: String(hiddenYear) })
    ).toHaveCount(0);
  });

  test('admin still sees the full history', async ({ adminPage }) => {
    await adminPage.goto(`/admin/apartments/${seed.hoaId}/${seed.apartmentId}`);

    await expect(adminPage.getByText(`Rok ${hiddenYear}`)).toBeVisible();
  });

  test('admin widens the window on the settings page', async ({
    page,
    adminPage,
  }) => {
    try {
      await adminPage.goto('/admin/settings');
      const input = adminPage.getByLabel(YEARS_INPUT_LABEL);
      await expect(input).toHaveValue(
        String(DEFAULT_TENANT_HISTORY_YEARS_BACK)
      );

      await adminPage.getByRole('button', { name: 'Więcej lat' }).click();
      await expect(input).toHaveValue(String(HIDDEN_OFFSET));
      await expect(
        adminPage.getByText(`Mieszkańcy widzą lata ${hiddenYear}–${seed.year}`)
      ).toBeVisible();
      await adminPage.getByRole('button', { name: 'Zapisz' }).click();
      await expect(adminPage.getByText('Zapisano ustawienia')).toBeVisible();

      await tenantPage(page);
      // Display reads come from the replica, which can trail the save by a few
      // seconds, so reload until the widened window shows up.
      await expect(async () => {
        await page.goto('/dashboard/payments');
        await expect(
          page.getByText(`Rok ${hiddenYear}`).filter({ visible: true })
        ).toBeVisible({ timeout: 2_000 });
      }).toPass({ timeout: 20_000, intervals: [1_000] });
    } finally {
      await setYearsBack(adminPage, DEFAULT_TENANT_HISTORY_YEARS_BACK);
    }
  });

  test('settings are listed in the admin navigation', async ({ adminPage }) => {
    await adminPage.goto('/admin');
    await adminPage.getByRole('link', { name: 'Ustawienia' }).first().click();
    await expect(adminPage).toHaveURL(/\/admin\/settings$/);
  });
});
