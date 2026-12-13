/**
 * Visual regression tests for the HTML content of transactional emails
 */

import { execFileSync } from 'child_process';

import { E2E_TOOL } from '../config/app-binary';
import { expect, test } from '../fixtures';

const EMAIL_APP_URL = 'https://ekartoteka.example.com';
const RECIPIENT_NAME = 'Anna Nowak';
const VOTING_TITLE = 'Uchwała w sprawie remontu dachu';
const LINK_VALID_MINUTES = 30;

// Emails use the recipient's system fonts, which differ per machine. Pin the
// metric-compatible fonts that ship with the Playwright browser dependencies.
const PINNED_FONTS = `
  body, body * { font-family: 'Liberation Sans', Arial, sans-serif !important; }
  body [style*='monospace'] { font-family: 'Liberation Mono', monospace !important; }
`;

/** The HTML of a message as the server builds it (`bin/e2etool email-preview`). */
function emailHtml(message: string, args: object): string {
  const output = execFileSync(
    E2E_TOOL,
    ['email-preview', message, JSON.stringify(args)],
    { env: { ...process.env, APP_URL: EMAIL_APP_URL } }
  );
  return (JSON.parse(output.toString()) as { html: string }).html;
}

const EMAILS: Record<string, [string, object]> = {
  'verification-email': [
    'verification',
    { token: 'token', name: RECIPIENT_NAME },
  ],
  'password-reset': ['passwordReset', { token: 'token', name: RECIPIENT_NAME }],
  'account-approved': ['accountApproved', { name: RECIPIENT_NAME }],
  'account-activation': [
    'accountActivation',
    {
      email: 'anna.nowak@example.com',
      tempPassword: 'Tymczasowe-Haslo-42',
      name: RECIPIENT_NAME,
    },
  ],
  'new-user-registration-admin': [
    'newUserAdmin',
    {
      userEmail: 'anna.nowak@example.com',
      userName: RECIPIENT_NAME,
      registrationDate: '2026-01-15 10:30',
    },
  ],
  'voting-notification': [
    'votingNotification',
    {
      votingId: 'voting-id',
      votingTitle: VOTING_TITLE,
      hoaName: 'Wspólnota Testowa',
      endsAt: '31 stycznia 2026 12:00',
      name: RECIPIENT_NAME,
    },
  ],
  'vote-confirmation': [
    'voteConfirmation',
    {
      token: 'token',
      votingTitle: VOTING_TITLE,
      ballots: [
        {
          apartment: 'ul. Testowa 11/1',
          answers: [{ question: 'Czy remontujemy dach?', answer: 'Za' }],
        },
        {
          apartment: 'ul. Testowa 11/2',
          answers: [{ question: 'Czy remontujemy dach?', answer: 'Przeciw' }],
        },
      ],
      validForMinutes: LINK_VALID_MINUTES,
      name: RECIPIENT_NAME,
    },
  ],
};

test.describe('Visual: emails', () => {
  for (const [name, [message, args]] of Object.entries(EMAILS)) {
    test(`${name} email`, async ({ page }) => {
      await page.setContent(emailHtml(message, args));
      await page.addStyleTag({ content: PINNED_FONTS });

      await expect(page).toHaveScreenshot(`${name}.png`, { fullPage: true });
    });
  }
});
