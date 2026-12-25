/**
 * Visual regression tests for the TOTP 2FA flows: the settings section, the
 * enrollment view with the QR code, and the second-factor step of the login
 * page. Network answers that would carry random secrets are stubbed with
 * fixed values so the snapshots stay stable.
 */

import type { Page } from '@playwright/test';

import { expect, freezeVisualDate, test } from '../fixtures';
import { TURNSTILE_VALID_TOKEN } from '../mocks/constants';
import { stubTurnstileWidget } from '../utils/mocks/turnstile-stub';
import { waitForScrollSettled } from '../utils/page/scroll';

/** Full-page shots draw the pinned header mid-page once a click scrolled the
 * tall profile page. Grow the viewport until the whole page fits instead, so
 * nothing scrolls and the header never pins. */
async function fitViewport(page: Page) {
  const width = page.viewportSize()?.width ?? 1280;
  for (let i = 0; i < 3; i++) {
    const height = await page.evaluate(
      () => document.documentElement.scrollHeight
    );
    if (height <= (page.viewportSize()?.height ?? 0)) return;
    await page.setViewportSize({ width, height: height + 40 });
  }
}

/** Full-page shots draw the pinned header mid-page after a click scrolled;
 * reset the scroll, wait for the header to un-stuck and its transition to
 * finish, then capture. */
async function snapshot(page: Page, name: string) {
  await page.evaluate(() => window.scrollTo(0, 0));
  await waitForScrollSettled(page);
  const header = page.locator('[data-stuck]').first();
  if ((await header.count()) > 0) {
    await expect(header).toHaveAttribute('data-stuck', 'false');
    // The un-stuck morph runs a transition; wait for the description to fade
    // back in instead of sleeping a fixed amount.
    const description = header.locator('p').first();
    if ((await description.count()) > 0) {
      await expect(description).toHaveCSS('opacity', '1');
    }
  }
  await expect(page).toHaveScreenshot(name, { fullPage: true });
}

const SETUP_ANSWER = {
  secret: 'JBSWY3DPEHPK3PXP',
  provisioningUri:
    'otpauth://totp/ATU%20Ekartoteka:user@example.com?secret=JBSWY3DPEHPK3PXP&issuer=ATU%20Ekartoteka',
  recoveryCodes: [
    'ABCD-EFGH-IJKL',
    'MNOP-QRST-UVWX',
    'YZAB-CDEF-GHIJ',
    'KLMN-OPQR-STUV',
    'WXYZ-AB23-4567',
    '89BC-DEF-GHJK',
    'LMNP-QRS-TUVW',
    'XYZ2-3456-789B',
    'CDEF-GHJK-LMNP',
    'QRST-UVWX-YZ23',
  ],
};

test.describe('Visual: TOTP 2FA', () => {
  test('disabled state on the profile page', async ({ visualPage }) => {
    await visualPage.goto('/dashboard/profile');
    await fitViewport(visualPage);
    await expect(
      visualPage.getByRole('button', {
        name: 'Włącz uwierzytelnianie dwuskładnikowe',
      })
    ).toBeVisible();

    await snapshot(visualPage, 'totp-disabled.png');
  });

  test('enrollment view with the QR code', async ({ visualPage }) => {
    // The real answer carries a random secret; a fixed one keeps the QR stable.
    await visualPage.route('**/api/account/totp/setup', (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify(SETUP_ANSWER),
      })
    );
    await visualPage.goto('/dashboard/profile');
    await fitViewport(visualPage);
    await visualPage
      .getByRole('button', { name: 'Włącz uwierzytelnianie dwuskładnikowe' })
      .click();
    await expect(visualPage.getByText('Pokaż klucz ręczny')).toBeVisible();

    await snapshot(visualPage, 'totp-enroll.png');
  });

  test('second-factor step of the login page', async ({ page }) => {
    await freezeVisualDate(page);
    await stubTurnstileWidget(page, TURNSTILE_VALID_TOKEN);
    // Credentials always ask for the second factor; no real account needed.
    await page.route('**/api/auth/login', (route) =>
      route.fulfill({
        status: 401,
        contentType: 'application/json',
        body: JSON.stringify({ code: 'totp-required' }),
      })
    );

    await page.goto('/login');
    await page.getByLabel('Email').fill('user@example.com');
    await page.getByLabel('Hasło', { exact: true }).fill('password123');
    await page
      .getByRole('button', { name: 'Zaloguj się', exact: true })
      .click();
    await expect(page.getByText('Weryfikacja dwuskładnikowa')).toBeVisible();

    await snapshot(page, 'totp-login-step.png');
  });

  test('recovery code input of the login page', async ({ page }) => {
    await freezeVisualDate(page);
    await stubTurnstileWidget(page, TURNSTILE_VALID_TOKEN);
    await page.route('**/api/auth/login', (route) =>
      route.fulfill({
        status: 401,
        contentType: 'application/json',
        body: JSON.stringify({ code: 'totp-required' }),
      })
    );

    await page.goto('/login');
    await page.getByLabel('Email').fill('user@example.com');
    await page.getByLabel('Hasło', { exact: true }).fill('password123');
    await page
      .getByRole('button', { name: 'Zaloguj się', exact: true })
      .click();
    await page.getByRole('button', { name: 'Użyj kodu odzyskiwania' }).click();
    await expect(page.getByLabel('Kod odzyskiwania')).toBeVisible();

    await snapshot(page, 'totp-login-recovery.png');
  });
});
