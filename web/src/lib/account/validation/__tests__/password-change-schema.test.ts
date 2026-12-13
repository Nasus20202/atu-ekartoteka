import { describe, expect, it } from 'vitest';

import { passwordChangeSchema } from '@/lib/account/validation/password-change-schema';
import { MIN_PASSWORD_LENGTH } from '@/lib/auth/rules/password-rules';
import { PASSWORDS_MISMATCH_MESSAGE } from '@/lib/auth/validation/password-schemas';

const LONG_ENOUGH = 'a'.repeat(MIN_PASSWORD_LENGTH);
const CURRENT_PASSWORD_REQUIRED_MESSAGE =
  'Obecne hasło jest wymagane aby zmienić hasło';
const PROFILE_PASSWORD_TOO_SHORT_MESSAGE = `Hasło musi mieć minimum ${MIN_PASSWORD_LENGTH} znaków`;

function issuesOf(value: {
  currentPassword: string;
  newPassword: string;
  confirmPassword: string;
}) {
  const result = passwordChangeSchema.safeParse({ name: 'Jan', ...value });
  if (result.success) return [];
  return result.error.issues.map((issue) => [issue.path[0], issue.message]);
}

describe('passwordChangeSchema', () => {
  it('checks nothing when the new password is left empty', () => {
    expect(
      issuesOf({ currentPassword: '', newPassword: '', confirmPassword: 'x' })
    ).toEqual([]);
  });

  it('accepts a change with the current password and a matching, long password', () => {
    expect(
      issuesOf({
        currentPassword: 'old',
        newPassword: LONG_ENOUGH,
        confirmPassword: LONG_ENOUGH,
      })
    ).toEqual([]);
  });

  it('requires the current password for a new one', () => {
    expect(
      issuesOf({
        currentPassword: '',
        newPassword: LONG_ENOUGH,
        confirmPassword: LONG_ENOUGH,
      })
    ).toEqual([['currentPassword', CURRENT_PASSWORD_REQUIRED_MESSAGE]]);
  });

  it('reports a mismatch and a short password', () => {
    expect(
      issuesOf({
        currentPassword: 'old',
        newPassword: 'short',
        confirmPassword: 'other',
      })
    ).toEqual([
      ['confirmPassword', PASSWORDS_MISMATCH_MESSAGE],
      ['newPassword', PROFILE_PASSWORD_TOO_SHORT_MESSAGE],
    ]);
  });
});
