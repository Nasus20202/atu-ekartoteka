/**
 * Visual regression tests for the TOTP 2FA settings section.
 */

import { expect, test } from '../fixtures';

test.describe('Visual: TOTP 2FA section', () => {
  test('disabled state on profile page', async ({ visualPage }) => {
    await visualPage.goto('/dashboard/profile');

    const section = visualPage
      .locator('text=Uwierzytelnianie dwuskładnikowe')
      .locator('..');
    await expect(section).toHaveScreenshot('totp-section-disabled.png');
  });
});
