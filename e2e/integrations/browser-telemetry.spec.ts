/**
 * With OpenTelemetry enabled the SPA sends one span per page view through the
 * app, and the server spans of the page's API calls join the same trace.
 */

import { expect, test } from '../fixtures';
import { submitLoginForm } from '../utils/accounts/auth-forms';
import { createCredentialsUser } from '../utils/accounts/create-credentials-user';
import { E2E_PASSWORD } from '../utils/accounts/test-credentials';
import {
  EXPORT_TIMEOUT_MS,
  pollUntil,
  SERVER_SPAN_KIND,
  SERVICE_NAME,
} from '../utils/mocks/otlp';
import { listSpans } from '../utils/mocks/otlp-capture';

const BROWSER_SERVICE_NAME = `${SERVICE_NAME}-web`;
const DASHBOARD_PAGE_SPAN = 'page /dashboard';
const PRIVACY_PATH = '/privacy';

test.describe('Browser telemetry', () => {
  test('a page view is one trace with the server spans of its API calls', async ({
    page,
    request,
  }) => {
    const email = `browser-trace-${Date.now()}@e2e-test.com`;
    await createCredentialsUser({
      email,
      password: E2E_PASSWORD,
      name: 'Browser',
    });
    await submitLoginForm(page, email, E2E_PASSWORD);
    await expect(page).toHaveURL(/\/dashboard/);
    // Leaving the page ends its span and flushes it.
    await page.goto(PRIVACY_PATH);

    const joined = await pollUntil(async () => {
      const spans = await listSpans(request);
      return spans.find(
        (pageSpan) =>
          pageSpan.serviceName === BROWSER_SERVICE_NAME &&
          pageSpan.name.startsWith(DASHBOARD_PAGE_SPAN) &&
          spans.some(
            (server) =>
              server.traceId === pageSpan.traceId &&
              server.serviceName === SERVICE_NAME &&
              server.kind === SERVER_SPAN_KIND
          )
      );
    }, EXPORT_TIMEOUT_MS);

    expect(joined.attributes['page.route']).toMatch(/^\/dashboard/);
  });
});
