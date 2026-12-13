import { z } from 'zod';

import { MIN_PASSWORD_LENGTH } from '@/lib/auth/rules/password-rules';
import { PASSWORDS_MISMATCH_MESSAGE } from '@/lib/auth/validation/password-schemas';

const CURRENT_PASSWORD_REQUIRED_MESSAGE =
  'Obecne hasło jest wymagane aby zmienić hasło';
const PROFILE_PASSWORD_TOO_SHORT_MESSAGE = `Hasło musi mieć minimum ${MIN_PASSWORD_LENGTH} znaków`;

/**
 * Optional password change on the profile page. Nothing is checked while the
 * new password is empty; then the current password, the match and the length
 * are required.
 */
export const passwordChangeSchema = z
  .object({
    name: z.string(),
    currentPassword: z.string(),
    newPassword: z.string(),
    confirmPassword: z.string(),
  })
  .superRefine((value, ctx) => {
    if (!value.newPassword) return;

    if (!value.currentPassword) {
      ctx.addIssue({
        code: 'custom',
        message: CURRENT_PASSWORD_REQUIRED_MESSAGE,
        path: ['currentPassword'],
      });
    }
    if (value.newPassword !== value.confirmPassword) {
      ctx.addIssue({
        code: 'custom',
        message: PASSWORDS_MISMATCH_MESSAGE,
        path: ['confirmPassword'],
      });
    }
    if (value.newPassword.length < MIN_PASSWORD_LENGTH) {
      ctx.addIssue({
        code: 'custom',
        message: PROFILE_PASSWORD_TOO_SHORT_MESSAGE,
        path: ['newPassword'],
      });
    }
  });
