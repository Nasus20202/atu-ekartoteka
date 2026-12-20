/**
 * Registration sends real emails to the SMTP mock: the verification link for
 * the user and the approval request for the admins. The link can be resent.
 */

import { expect, test } from '../fixtures';
import { createUnverifiedUser } from '../utils/accounts/create-unverified-user';
import { ADMIN_EMAIL, E2E_PASSWORD } from '../utils/accounts/test-credentials';
import { expectDeliveredEmail } from '../utils/mocks/email-assertions';
import {
  extractLink,
  listMail,
  loginWithTurnstile,
  stubTurnstileWidget,
  TURNSTILE_VALID_TOKEN,
  waitForMail,
} from '../utils/mocks/mock-server';

const VERIFICATION_SUBJECT = 'Potwierdź swój adres email';
const ADMIN_NOTICE_SUBJECT =
  'Nowa rejestracja użytkownika - wymaga zatwierdzenia';

test.describe('Registration emails', () => {
  test('the verification email link verifies the address', async ({
    page,
    request,
  }) => {
    const email = `verify-${Date.now()}@e2e-test.com`;
    await stubTurnstileWidget(page, TURNSTILE_VALID_TOKEN);

    await page.goto('/register');
    await page.getByLabel('Email').fill(email);
    await page.getByLabel('Imię i nazwisko').fill('Mail Verify User');
    await page.getByLabel('Hasło', { exact: true }).fill(E2E_PASSWORD);
    await page.getByLabel('Potwierdź hasło').fill(E2E_PASSWORD);
    await page.getByRole('button', { name: /Zarejestruj się/i }).click();
    await expect(page).toHaveURL(/\/dashboard/);

    const mail = await waitForMail(request, email, {
      subject: VERIFICATION_SUBJECT,
    });
    expectDeliveredEmail(mail, {
      to: email,
      subject: VERIFICATION_SUBJECT,
      both: ['Mail Verify User', 'Dziękujemy za rejestrację'],
      html: ['Potwierdź adres email'],
      text: ['Link wygaśnie za 24 godziny'],
      linkPath: '/verify-email?token=',
    });

    await page.goto(extractLink(mail, '/verify-email'));

    await expect(page.getByText('Email zweryfikowany!')).toBeVisible();
  });

  test('admins are told about the new registration', async ({
    page,
    request,
  }) => {
    const email = `notify-${Date.now()}@e2e-test.com`;
    await stubTurnstileWidget(page, TURNSTILE_VALID_TOKEN);

    await page.goto('/register');
    await page.getByLabel('Email').fill(email);
    await page.getByLabel('Hasło', { exact: true }).fill(E2E_PASSWORD);
    await page.getByLabel('Potwierdź hasło').fill(E2E_PASSWORD);
    await page.getByRole('button', { name: /Zarejestruj się/i }).click();
    await expect(page).toHaveURL(/\/dashboard/);

    const notice = await waitForMail(request, ADMIN_EMAIL, {
      subject: ADMIN_NOTICE_SUBJECT,
      contains: email,
    });
    expectDeliveredEmail(notice, {
      to: ADMIN_EMAIL,
      subject: ADMIN_NOTICE_SUBJECT,
      both: [email, 'Nowy użytkownik zarejestrował się w systemie'],
      html: ['Otwórz panel administracyjny'],
      linkPath: '/admin/users',
    });
  });
});

test.describe('Resent verification email', () => {
  test('is sent once, and its link verifies the address', async ({
    page,
    request,
  }) => {
    const email = `resend-${Date.now()}@e2e-test.com`;
    await createUnverifiedUser(email);
    await loginWithTurnstile(page, email, E2E_PASSWORD);
    const banner = page.getByText('Twój adres email wymaga weryfikacji');
    const resend = page.getByRole('button', { name: 'Wyślij ponownie' });

    await resend.click();
    await expect(
      page.getByText('Email weryfikacyjny został wysłany')
    ).toBeVisible();
    const mail = await waitForMail(request, email, {
      subject: VERIFICATION_SUBJECT,
    });
    expectDeliveredEmail(mail, {
      to: email,
      subject: VERIFICATION_SUBJECT,
      both: ['Dziękujemy za rejestrację'],
      linkPath: '/verify-email?token=',
    });

    await resend.click();
    await expect(
      page.getByText(/Poczekaj \d+ min przed ponownym wysłaniem/)
    ).toBeVisible();
    expect(await listMail(request, email)).toHaveLength(1);

    await page.goto(extractLink(mail, '/verify-email'));
    await expect(page.getByText('Email zweryfikowany!')).toBeVisible();

    await page.goto('/dashboard');
    await expect(page.getByRole('heading').first()).toBeVisible();
    await expect(banner).toHaveCount(0);
  });
});
