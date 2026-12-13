import { describe, expect, it } from 'vitest';

import {
  MIN_PASSWORD_LENGTH,
  PASSWORD_TOO_SHORT_MESSAGE,
} from '@/lib/auth/rules/password-rules';
import {
  newPasswordSchema,
  PASSWORDS_MISMATCH_MESSAGE,
  registerSchema,
} from '@/lib/auth/validation/password-schemas';

const LONG_ENOUGH = 'a'.repeat(MIN_PASSWORD_LENGTH);

function messages(
  schema: typeof newPasswordSchema | typeof registerSchema,
  value: object
) {
  const result = schema.safeParse(value);
  if (result.success) return [];
  return result.error.issues.map((issue) => [issue.path[0], issue.message]);
}

describe('newPasswordSchema', () => {
  it('accepts a password of the minimum length that is repeated exactly', () => {
    expect(
      newPasswordSchema.safeParse({
        password: LONG_ENOUGH,
        confirmPassword: LONG_ENOUGH,
      }).success
    ).toBe(true);
  });

  it('reports a password shorter than the minimum', () => {
    expect(
      messages(newPasswordSchema, {
        password: 'short',
        confirmPassword: 'short',
      })
    ).toEqual([['password', PASSWORD_TOO_SHORT_MESSAGE]]);
  });

  it('reports a confirmation that does not repeat the password', () => {
    expect(
      messages(newPasswordSchema, {
        password: LONG_ENOUGH,
        confirmPassword: `${LONG_ENOUGH}x`,
      })
    ).toEqual([['confirmPassword', PASSWORDS_MISMATCH_MESSAGE]]);
  });

  it('reports both problems when the password is short and differs', () => {
    expect(
      messages(newPasswordSchema, { password: 'a', confirmPassword: 'b' })
    ).toEqual([
      ['password', PASSWORD_TOO_SHORT_MESSAGE],
      ['confirmPassword', PASSWORDS_MISMATCH_MESSAGE],
    ]);
  });
});

describe('registerSchema', () => {
  it('checks the passwords and ignores the name and e-mail', () => {
    expect(
      messages(registerSchema, {
        name: '',
        email: 'a@b.pl',
        password: LONG_ENOUGH,
        confirmPassword: 'different1',
      })
    ).toEqual([['confirmPassword', PASSWORDS_MISMATCH_MESSAGE]]);
    expect(
      registerSchema.safeParse({
        name: '',
        email: 'a@b.pl',
        password: LONG_ENOUGH,
        confirmPassword: LONG_ENOUGH,
      }).success
    ).toBe(true);
  });
});
