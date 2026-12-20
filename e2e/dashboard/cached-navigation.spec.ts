/**
 * Revisiting a page shows the cached data at once (no skeleton) and
 * revalidates in the background.
 */

import { expect, login, test } from '../fixtures';
import { createMixedPaymentsUser } from '../utils/accounts/create-mixed-payments-user';
import { deleteUserAndApartmentsByEmail } from '../utils/accounts/delete-user-and-apartments-by-email';
import { USER_PASSWORD } from '../utils/accounts/test-credentials';

test.describe.serial('Cached navigation', () => {
  let email: string;

  test.beforeEach(async () => {
    email = (await createMixedPaymentsUser()).email;
  });

  test.afterEach(async () => {
    await deleteUserAndApartmentsByEmail(email);
  });

  test('second visit shows content immediately without a skeleton', async ({
    page,
  }) => {
    await login(page, email, USER_PASSWORD);
    await expect(page.getByTestId(/skeleton/)).toHaveCount(0);

    await page.goto('/dashboard/votings');
    await expect(
      page.getByText(/głosowanie|Brak zaplanowanych/i).first()
    ).toBeVisible();

    await page.goto('/dashboard');
    // Cached data is there on the first paint of the revisit.
    await expect(page.getByTestId(/skeleton/)).toHaveCount(0);
    await expect(page.getByText(/nalicze|wpłat|lokal/i).first()).toBeVisible();
  });
});
