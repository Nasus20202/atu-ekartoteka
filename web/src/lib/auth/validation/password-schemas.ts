import { z } from 'zod';

import {
  MIN_PASSWORD_LENGTH,
  PASSWORD_TOO_SHORT_MESSAGE,
} from '@/lib/auth/rules/password-rules';

export const PASSWORDS_MISMATCH_MESSAGE = 'Hasła nie są identyczne';

interface PasswordPair {
  password: string;
  confirmPassword: string;
}

/** A new password typed twice: long enough, and the second entry repeats the first. */
function checkPasswordPair(
  { password, confirmPassword }: PasswordPair,
  ctx: z.RefinementCtx
) {
  if (password.length < MIN_PASSWORD_LENGTH) {
    ctx.addIssue({
      code: 'custom',
      message: PASSWORD_TOO_SHORT_MESSAGE,
      path: ['password'],
    });
  }
  if (password !== confirmPassword) {
    ctx.addIssue({
      code: 'custom',
      message: PASSWORDS_MISMATCH_MESSAGE,
      path: ['confirmPassword'],
    });
  }
}

/** Password change without other fields (reset password, forced change). */
export const newPasswordSchema = z
  .object({ password: z.string(), confirmPassword: z.string() })
  .superRefine(checkPasswordPair);

export const registerSchema = z
  .object({
    name: z.string(),
    email: z.string(),
    password: z.string(),
    confirmPassword: z.string(),
  })
  .superRefine(checkPasswordPair);
