/**
 * PDF download E2E tests - tenant flows
 */

import { expect, test } from '../fixtures';
import { CURRENT_MONTH_YEAR } from '../utils/page/date-utils';
import { openChargesMonth } from '../utils/page/navigation';

async function getApartmentIdFromPaymentsPage(
  userPage: import('@playwright/test').Page
): Promise<string> {
  await userPage.goto('/dashboard/payments');
  const currentYear = new Date().getFullYear();
  await userPage
    .getByText(`Rok ${currentYear}`)
    .filter({ visible: true })
    .click();
  await userPage.waitForURL(/\/dashboard\/payments\/[a-f0-9-]+\/\d{4}/, {
    timeout: 10000,
  });
  const url = userPage.url();
  const match = url.match(/\/dashboard\/payments\/([a-f0-9-]+)\/\d{4}/);
  if (!match) throw new Error(`Could not extract apartmentId from URL: ${url}`);
  return match[1];
}

test.describe('PDF Download - Tenant', () => {
  test.describe('Charges PDF', () => {
    test('tenant can download charges PDF', async ({ userPage }) => {
      const apartmentId = await getApartmentIdFromPaymentsPage(userPage);

      await userPage.goto(`/dashboard/charges/${apartmentId}`);
      await openChargesMonth(userPage, CURRENT_MONTH_YEAR);
      await expect(
        userPage.getByRole('button', { name: /Pobierz PDF/i }).first()
      ).toBeVisible();

      const downloadPromise = userPage.waitForEvent('download');
      await userPage
        .getByRole('button', { name: /Pobierz PDF/i })
        .first()
        .click();
      const download = await downloadPromise;

      expect(download.suggestedFilename()).toMatch(/^naliczenia-.+\.pdf$/);
    });
  });

  test.describe('Current notice PDF', () => {
    test('tenant downloads the notice PDF from the dashboard', async ({
      userPage,
    }) => {
      await userPage.goto('/dashboard');
      const totalBox = userPage
        .locator('div.rounded-lg')
        .filter({ hasText: 'Łączna kwota do zapłaty' });
      const button = totalBox.getByRole('button', { name: /Pobierz PDF/i });
      await expect(button).toBeVisible();

      const downloadPromise = userPage.waitForEvent('download');
      await button.click();
      const download = await downloadPromise;

      expect(download.suggestedFilename()).toMatch(
        /^naliczenia-biezace-\d{4}-\d{2}-\d{2}\.pdf$/
      );
    });
  });

  test.describe('Payments PDF', () => {
    test('tenant can download payment PDF', async ({ userPage }) => {
      await userPage.goto('/dashboard/payments');

      const currentYear = new Date().getFullYear();
      await userPage
        .getByText(`Rok ${currentYear}`)
        .filter({ visible: true })
        .click();

      await userPage.waitForURL(/\/dashboard\/payments\/[a-f0-9-]+\/\d{4}/, {
        timeout: 10000,
      });

      const downloadPromise = userPage.waitForEvent('download');
      await userPage.getByRole('button', { name: /Pobierz PDF/i }).click();
      const download = await downloadPromise;

      expect(download.suggestedFilename()).toMatch(/^wplaty-.+\.pdf$/);
    });
  });
});
