/**
 * Visual regression test for the admin settings page.
 */

import { expect, test } from '../fixtures';
import { getVisualDatabaseUrl } from '../utils/db/database-urls';
import { setPrivacyPolicy as setPolicyIn } from '../utils/db/privacy-policy';
import { expectNoHorizontalOverflow } from '../utils/page/expect-no-horizontal-overflow';

// The settings page shows whether a policy is published, and the privacy
// policy spec publishes and clears it on the same database: start from the
// unpublished state the snapshot expects, and wait out a publish that is
// still in flight on the replica.
test.beforeAll(async () => {
  await setPolicyIn(null, getVisualDatabaseUrl(process.env.DATABASE_URL ?? ''));
});

test.describe('Visual: admin settings', () => {
  test('settings page', async ({ visualAdminPage }) => {
    await expect
      .poll(
        async () =>
          visualAdminPage.evaluate(async () => {
            const response = await fetch('/api/admin/settings');
            const body = (await response.json()) as {
              privacyPolicy?: string | null;
            };
            return body.privacyPolicy ?? null;
          }),
        { timeout: 30_000 }
      )
      .toBeNull();

    await visualAdminPage.goto('/admin/settings');
    await expect(
      visualAdminPage.getByText('Historia dla mieszkańców')
    ).toBeVisible();
    await expectNoHorizontalOverflow(visualAdminPage);

    await expect(visualAdminPage).toHaveScreenshot('settings.png', {
      fullPage: true,
    });
  });
});
