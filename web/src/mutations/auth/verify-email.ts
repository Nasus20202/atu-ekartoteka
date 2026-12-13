import type { MutationResult } from '@/mutations/mutation-result';
import { sendResultMutation } from '@/platform/api/mutation';

/** Marks the email as verified when the token is valid and unused. */
export function verifyEmail(token: string): Promise<MutationResult<void>> {
  return sendResultMutation('POST', '/api/auth/email/verify', {
    token,
  });
}
