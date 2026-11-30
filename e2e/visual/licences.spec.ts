/**
 * Visual regression tests for the licences page. The package list is replaced
 * with a fixture, so the snapshot does not change when a dependency does.
 */

import { readFileSync } from 'node:fs';

import { expect, test } from '../fixtures';

const packages = JSON.parse(
  readFileSync(
    new URL('./fixtures/third-party-packages.json', import.meta.url),
    'utf8'
  )
);

test.describe('Visual: licences page', () => {
  test.beforeEach(async ({ page }) => {
    await page.route('**/licenses/third-party-packages.json', (route) =>
      route.fulfill({ json: packages })
    );
  });

  test('licences page with one licence group open', async ({ page }) => {
    await page.goto('/licenses');
    await expect(
      page.getByRole('heading', { name: 'Biblioteki innych autorów (6)' })
    ).toBeVisible();

    await page.locator('summary').first().click();
    await expect(page.locator('details[open] li').first()).toBeVisible();

    await expect(page).toHaveScreenshot('licences.png', { fullPage: true });
  });
});
