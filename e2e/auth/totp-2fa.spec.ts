/**
 * TOTP 2FA tests: enrollment from account settings, login with a second
 * factor, and recovery code sign-in.
 */

import { createHmac } from 'node:crypto';

import { expect, login, test } from '../fixtures';
import { createCredentialsUser } from '../utils/accounts/create-credentials-user';
import { deleteUserAndApartmentsByEmail } from '../utils/accounts/delete-user-and-apartments-by-email';
import { E2E_PASSWORD } from '../utils/accounts/test-credentials';

const B32_ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';

function base32Decode(input: string): Buffer {
  let bits = 0;
  let value = 0;
  const out: number[] = [];
  for (const char of input.toUpperCase().replace(/=+$/, '')) {
    const index = B32_ALPHABET.indexOf(char);
    if (index < 0) throw new Error(`invalid base32: ${char}`);
    value = (value << 5) | index;
    bits += 5;
    if (bits >= 8) {
      out.push((value >>> (bits - 8)) & 0xff);
      bits -= 8;
    }
  }
  return Buffer.from(out);
}

/** RFC 6238 TOTP code for a base32 secret at a given time (defaults to now). */
function totpCode(secret: string, at = new Date()): string {
  const key = base32Decode(secret);
  const counter = Math.floor(at.getTime() / 1000 / 30);
  const message = Buffer.alloc(8);
  message.writeBigUInt64BE(BigInt(counter));
  const hash = createHmac('sha1', key).update(message).digest();
  const offset = hash[hash.length - 1] & 0x0f;
  const binary =
    ((hash[offset] & 0x7f) << 24) |
    (hash[offset + 1] << 16) |
    (hash[offset + 2] << 8) |
    hash[offset + 3];
  return String(binary % 1_000_000).padStart(6, '0');
}

test.describe('TOTP 2FA', () => {
  const email = `totp-${Date.now()}@e2e-test.com`;

  test.afterEach(async () => {
    await deleteUserAndApartmentsByEmail(email);
  });

  test('full flow: enable, login with TOTP, login with recovery code', async ({
    page,
  }) => {
    await createCredentialsUser({
      email,
      password: E2E_PASSWORD,
      name: 'TOTP Test User',
    });

    // Sign in and open the profile page.
    await login(page, email, E2E_PASSWORD);
    await page.goto('/dashboard/profile');

    // Start 2FA enrollment.
    await page
      .getByRole('button', { name: 'Włącz uwierzytelnianie dwuskładnikowe' })
      .click();

    // The QR code and the code input appear.
    await expect(page.locator('svg').first()).toBeVisible();
    await expect(page.getByText('Kod uwierzytelniający')).toBeVisible();

    // Reveal the manual key to read the secret.
    await page.getByRole('button', { name: 'Pokaż klucz ręczny' }).click();
    const secret = await page.locator('input[readonly]').first().inputValue();
    expect(secret.length).toBeGreaterThan(0);

    // Confirm with a valid TOTP code — auto-submits on the sixth digit.
    const code = totpCode(secret);
    const otpInput = page.locator('input[autocomplete="one-time-code"]');
    await otpInput.fill(code);

    // Recovery codes are shown once.
    await expect(page.getByText('Zapisałem kody')).toBeVisible();
    const recoveryCodes = await page
      .locator('.font-mono.text-sm > div')
      .allTextContents();
    expect(recoveryCodes).toHaveLength(10);
    await page.getByRole('button', { name: 'Zapisałem kody' }).click();

    // The section now shows the enabled state.
    await expect(
      page.getByRole('button', { name: 'Wyłącz 2FA' })
    ).toBeVisible();

    // Sign out and back in: the second factor step appears.
    await page.getByRole('button', { name: /Wyloguj|Sign out/i }).click();
    await page.goto('/login');
    await page.getByLabel('Email').fill(email);
    await page.getByLabel('Hasło', { exact: true }).fill(E2E_PASSWORD);
    await page.getByRole('button', { name: 'Zaloguj się' }).click();

    // The TOTP step replaces the credentials form.
    await expect(
      page.getByRole('heading', { name: 'Weryfikacja dwuskładnikowa' })
    ).toBeVisible();
    await expect(page.getByLabel('Email')).toBeHidden();

    // Wrong code shows the TOTP-specific error and clears the input.
    await page.locator('input[autocomplete="one-time-code"]').fill('000000');
    await expect(
      page.getByText('Nieprawidłowy kod uwierzytelniający')
    ).toBeVisible();

    // Valid code signs in (auto-submits).
    await page
      .locator('input[autocomplete="one-time-code"]')
      .fill(totpCode(secret));
    await page.waitForURL('**/dashboard**', { timeout: 10_000 });

    // Sign out, then sign in with a recovery code instead of TOTP.
    await page.getByRole('button', { name: /Wyloguj|Sign out/i }).click();
    await page.goto('/login');
    await page.getByLabel('Email').fill(email);
    await page.getByLabel('Hasło', { exact: true }).fill(E2E_PASSWORD);
    await page.getByRole('button', { name: 'Zaloguj się' }).click();
    await expect(
      page.getByRole('heading', { name: 'Weryfikacja dwuskładnikowa' })
    ).toBeVisible();

    await page
      .locator('input[autocomplete="one-time-code"]')
      .fill(recoveryCodes[0].replace(/-/g, ''));
    await page.waitForURL('**/dashboard**', { timeout: 10_000 });

    // The same recovery code must not work twice.
    await page.getByRole('button', { name: /Wyloguj|Sign out/i }).click();
    await page.goto('/login');
    await page.getByLabel('Email').fill(email);
    await page.getByLabel('Hasło', { exact: true }).fill(E2E_PASSWORD);
    await page.getByRole('button', { name: 'Zaloguj się' }).click();
    await expect(
      page.getByRole('heading', { name: 'Weryfikacja dwuskładnikowa' })
    ).toBeVisible();
    await page
      .locator('input[autocomplete="one-time-code"]')
      .fill(recoveryCodes[0].replace(/-/g, ''));
    await expect(
      page.getByText('Nieprawidłowy kod uwierzytelniający')
    ).toBeVisible();
  });
});
