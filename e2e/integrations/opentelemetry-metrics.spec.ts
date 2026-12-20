/**
 * Every custom metric the app records is exported. The flows run first, in
 * order, then the spec waits for an export that carries all of them. Metrics
 * are pushed every few seconds and counters only grow, so one export is enough.
 */

import { expect, test } from '../fixtures';
import { row } from '../support/settlement-pdf/fixture-page';
import { renderFixturePdf } from '../support/settlement-pdf/render-fixture-pdf';
import {
  expectLoginRejected,
  submitLoginForm,
  submitRegistrationForm,
} from '../utils/accounts/auth-forms';
import { createCredentialsUser } from '../utils/accounts/create-credentials-user';
import { inviteOwner } from '../utils/accounts/invite-owner';
import {
  ADMIN_EMAIL,
  ADMIN_PASSWORD,
  E2E_PASSWORD,
  RESET_NEW_PASSWORD,
  WRONG_PASSWORD,
} from '../utils/accounts/test-credentials';
import { createUniqueUnassignedApartment } from '../utils/hoa/create-unique-unassigned-apartment';
import {
  extractLink,
  loginWithTurnstile,
  stubTurnstileWidget,
  TURNSTILE_INVALID_TOKEN,
  TURNSTILE_VALID_TOKEN,
  waitForMail,
} from '../utils/mocks/mock-server';
import {
  hasMetricPoint,
  latestPointValue,
  METRIC_EXPORT_TIMEOUT_MS,
  pollUntil,
} from '../utils/mocks/otlp';
import { listMetrics } from '../utils/mocks/otlp-capture';
import {
  DB_SIZE_METRIC,
  EXPECTED_POINTS,
  hasImportRunOfType,
  TRACKED_TABLES,
  USER_TABLE,
  VOTING_COUNT_METRIC,
  VOTING_STATUSES,
} from '../utils/mocks/otlp-metric-expectations';
import { previewSettlementFile } from '../utils/settlements/settlement-preview';

const SECOND_MS = 1000;
// Room for the flows before the export wait: the cap costs nothing when they are fast
const METRIC_TEST_MARGIN_MS = 100 * SECOND_MS;
const VERIFICATION_SUBJECT = 'Potwierdź swój adres email';
const ADMIN_NOTICE_SUBJECT =
  'Nowa rejestracja użytkownika - wymaga zatwierdzenia';
const RESET_SUBJECT = 'Resetowanie hasła';
const SETTLEMENT_FILE_NAME = 'rozliczenie.pdf';

const METRIC_TEST_TIMEOUT_MS = METRIC_EXPORT_TIMEOUT_MS + METRIC_TEST_MARGIN_MS;

test.describe('OpenTelemetry metrics', () => {
  // The flows share state: each step relies on the one before it
  test.describe.configure({ mode: 'serial' });
  test.setTimeout(METRIC_TEST_TIMEOUT_MS);

  const email = `otel-metrics-${Date.now()}@e2e-test.com`;
  const resetEmail = `otel-reset-${Date.now()}@e2e-test.com`;

  test('credentials logins are counted by result and reason', async ({
    page,
  }) => {
    await createCredentialsUser({
      email,
      password: E2E_PASSWORD,
      name: 'Metrics',
    });

    await submitLoginForm(page, email, E2E_PASSWORD, TURNSTILE_INVALID_TOKEN);
    await expectLoginRejected(page);

    await submitLoginForm(page, `missing-${email}`, E2E_PASSWORD);
    await expectLoginRejected(page);

    await submitLoginForm(page, email, WRONG_PASSWORD);
    await expectLoginRejected(page);

    await submitLoginForm(page, email, E2E_PASSWORD);
    await expect(page).toHaveURL(/\/dashboard/);
  });

  test('registration and the verification link are counted', async ({
    page,
    request,
  }) => {
    const newUser = `otel-register-${Date.now()}@e2e-test.com`;
    await submitRegistrationForm(page, newUser, E2E_PASSWORD);
    await expect(page).toHaveURL(/\/dashboard/);

    const verification = await waitForMail(request, newUser, {
      subject: VERIFICATION_SUBJECT,
    });
    await waitForMail(request, ADMIN_EMAIL, {
      subject: ADMIN_NOTICE_SUBJECT,
      contains: newUser,
    });
    await page.goto(extractLink(verification, '/verify-email'));
    await expect(page.getByText('Email zweryfikowany!')).toBeVisible();
  });

  test('a password reset is counted', async ({ page, request }) => {
    await createCredentialsUser({
      email: resetEmail,
      password: E2E_PASSWORD,
      name: 'Reset Metrics',
    });
    await stubTurnstileWidget(page, TURNSTILE_VALID_TOKEN);

    await page.goto('/forgot-password');
    await page.getByLabel('Email').fill(resetEmail);
    await page
      .getByRole('button', { name: /Wyślij link resetowania/i })
      .click();

    const mail = await waitForMail(request, resetEmail, {
      subject: RESET_SUBJECT,
    });
    await page.goto(extractLink(mail, '/reset-password'));
    await page.getByLabel('Nowe hasło').fill(RESET_NEW_PASSWORD);
    await page.getByLabel('Potwierdź hasło').fill(RESET_NEW_PASSWORD);
    await page.getByRole('button', { name: /Zresetuj hasło/i }).click();
    await expect(
      page.getByText(/Hasło.*zmienione|sukces|zaloguj/i).first()
    ).toBeVisible();
  });

  test('an invitation is counted', async ({ page }) => {
    const apartment = await createUniqueUnassignedApartment();
    await loginWithTurnstile(page, ADMIN_EMAIL, ADMIN_PASSWORD);

    await inviteOwner(page, apartment.id);
    await expect(page.getByText(/Utworzono \d+ kont/i)).toBeVisible();
  });

  test('an import preview and a database validation are counted', async ({
    page,
  }) => {
    await loginWithTurnstile(page, ADMIN_EMAIL, ADMIN_PASSWORD);

    // A document that is not a settlement: the preview fails and writes nothing
    await page.goto('/admin/import');
    await previewSettlementFile(
      page,
      SETTLEMENT_FILE_NAME,
      await renderFixturePdf([[row('Faktura VAT 1/2026')]])
    );
    await expect(page.getByText(/Nierozpoznany dokument:/)).toBeVisible();

    await page.getByRole('button', { name: 'Waliduj dane' }).click();
    await expect(
      page.getByText(
        /Walidacja (zakończona pomyślnie|z uwagami|nie powiodła się)/
      )
    ).toBeVisible();
  });

  test('all custom metrics are exported', async ({ request }) => {
    const metrics = await pollUntil(async () => {
      const captured = await listMetrics(request);
      const complete =
        EXPECTED_POINTS.every(([name, attributes]) =>
          hasMetricPoint(captured, name, attributes)
        ) &&
        (latestPointValue(captured, DB_SIZE_METRIC, USER_TABLE) ?? 0) >= 1 &&
        hasImportRunOfType(captured, 'database_validation') &&
        VOTING_STATUSES.every(
          (status) =>
            latestPointValue(captured, VOTING_COUNT_METRIC, { status }) !==
            undefined
        );
      return complete ? captured : undefined;
    }, METRIC_EXPORT_TIMEOUT_MS);

    const tables = metrics
      .filter((metric) => metric.name === DB_SIZE_METRIC)
      .flatMap((metric) => metric.points)
      .map((point) => point.attributes.table);
    expect(tables).toEqual(expect.arrayContaining(TRACKED_TABLES));
    const statuses = metrics
      .filter((metric) => metric.name === VOTING_COUNT_METRIC)
      .flatMap((metric) => metric.points)
      .map((point) => point.attributes.status);
    expect(statuses).toEqual(expect.arrayContaining(VOTING_STATUSES));
    expect(
      latestPointValue(metrics, DB_SIZE_METRIC, USER_TABLE)
    ).toBeGreaterThanOrEqual(1);
  });
});
