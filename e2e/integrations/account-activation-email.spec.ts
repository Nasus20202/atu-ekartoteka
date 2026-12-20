/**
 * Creating accounts for apartments in bulk emails each owner the login
 * address and a temporary password.
 */

import { expect, test } from '../fixtures';
import { inviteOwner } from '../utils/accounts/invite-owner';
import {
  ADMIN_EMAIL,
  ADMIN_PASSWORD,
} from '../utils/accounts/test-credentials';
import { createUniqueUnassignedApartment } from '../utils/hoa/create-unique-unassigned-apartment';
import { expectDeliveredEmail } from '../utils/mocks/email-assertions';
import { loginWithTurnstile, waitForMail } from '../utils/mocks/mock-server';

const ACTIVATION_SUBJECT = 'Twoje konto zostało utworzone – ustaw nowe hasło';
const TEMP_PASSWORD_LINE = /Tymczasowe hasło\s+(\S+)/;

test('the owner receives the login email and a temporary password', async ({
  page,
  request,
  browser,
}) => {
  const apartment = await createUniqueUnassignedApartment();
  await loginWithTurnstile(page, ADMIN_EMAIL, ADMIN_PASSWORD);

  await inviteOwner(page, apartment.id);
  await expect(page.getByText(/Utworzono \d+ kont/i)).toBeVisible();

  const mail = await waitForMail(request, apartment.email, {
    subject: ACTIVATION_SUBJECT,
  });
  const tempPassword = mail.text.match(TEMP_PASSWORD_LINE)?.[1] ?? '';
  expect(tempPassword).not.toBe('');
  expectDeliveredEmail(mail, {
    to: apartment.email,
    subject: ACTIVATION_SUBJECT,
    both: [
      apartment.email,
      tempPassword,
      'Administrator utworzył dla Ciebie konto',
    ],
    html: ['Zaloguj się'],
    linkPath: '/login',
  });

  // The invited owner signs in from a fresh browser, like a real user would;
  // reusing the admin session can bounce the login page back to the admin area
  const ownerContext = await browser.newContext();
  const ownerPage = await ownerContext.newPage();
  try {
    await loginWithTurnstile(ownerPage, apartment.email, tempPassword);
    await expect(ownerPage).toHaveURL(/change-password|dashboard/);
  } finally {
    await ownerContext.close();
  }
});
