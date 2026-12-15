/**
 * Dashboard column lock on a phone: the columns stack and never lock.
 */

import { expect, test } from '../fixtures';

const PHONE_VIEWPORT = { width: 412, height: 915 };

test('leaves the dashboard columns unlocked on a phone', async ({
  userPage,
}) => {
  await userPage.setViewportSize(PHONE_VIEWPORT);
  await userPage.goto('/dashboard');
  const row = userPage.locator('main aside').locator('..');

  await expect(row.locator(':scope > aside')).toHaveCSS('position', 'static');
  await expect(row.locator(':scope > div')).toHaveCSS('position', 'static');
});
