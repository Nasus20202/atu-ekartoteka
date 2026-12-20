import { expect, test } from '@playwright/test';
import { randomUUID } from 'crypto';

import {
  TURNSTILE_INVALID_TOKEN,
  TURNSTILE_VALID_TOKEN,
} from '../mocks/constants';
import { MOCK_URL } from '../utils/mocks/mock-server';

const REDIRECT_URI = `${MOCK_URL}/health`;

test.describe('Mock pages', () => {
  test('the overview links to every page', async ({ page }) => {
    for (const title of ['Inbox', 'Google sign-in', 'Turnstile', 'Telemetry']) {
      await page.goto(MOCK_URL);
      await page
        .getByRole('main')
        .getByRole('link', { name: new RegExp(`^${title}`) })
        .click();
      await expect(
        page.getByRole('heading', { level: 1, name: title })
      ).toBeVisible();
    }
  });

  test('a link changes the page without loading it again', async ({ page }) => {
    await page.goto(MOCK_URL);
    const loadedAt = await page.evaluate(() => performance.timeOrigin);
    await page
      .getByRole('navigation', { name: 'Mock services' })
      .getByRole('link', { name: 'Telemetry' })
      .click();
    await page.getByRole('link', { name: 'Logs', exact: true }).click();
    await expect(page).toHaveURL(`${MOCK_URL}/telemetry/logs`);
    await page.goBack();
    await expect(page).toHaveURL(`${MOCK_URL}/telemetry/traces`);
    expect(await page.evaluate(() => performance.timeOrigin)).toBe(loadedAt);
  });

  test('the Google form signs in and the sign-in is listed', async ({
    page,
  }) => {
    const email = `form-${randomUUID()}@example.com`;
    const request = new URLSearchParams({
      redirect_uri: REDIRECT_URI,
      state: 'kept',
    });
    await page.goto(`${MOCK_URL}/google/authorize?${request}`);
    await page.getByLabel('Email').fill(email);
    await page.getByRole('button', { name: 'Continue' }).click();
    await expect(page).toHaveURL(/\/health\?code=\w+&state=kept$/);

    await page.goto(`${MOCK_URL}/google`);
    await expect(
      page.getByRole('row', { name: email }).getByText('Sign-in form')
    ).toBeVisible();
  });

  test('Turnstile checks are listed without their token', async ({
    page,
    request,
  }) => {
    for (const response of [TURNSTILE_VALID_TOKEN, TURNSTILE_INVALID_TOKEN]) {
      await request.post(`${MOCK_URL}/turnstile/siteverify`, {
        form: { response },
      });
    }
    await page.goto(`${MOCK_URL}/turnstile`);
    await expect(
      page.getByRole('row', { name: /Refused Unknown token/ }).first()
    ).toBeVisible();
    await expect(
      page.getByRole('row', { name: /Passed E2E test token/ }).first()
    ).toBeVisible();
    await expect(page.getByText(TURNSTILE_INVALID_TOKEN)).toHaveCount(0);
  });
});
