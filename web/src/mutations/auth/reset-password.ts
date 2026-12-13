import type { MutationResult } from '@/mutations/mutation-result';
import { sendResultMutation } from '@/platform/api/mutation';

interface ResetPasswordInput {
  token: string;
  password: string;
  turnstileToken: string | null;
}

/** Sets a new password for the account behind a valid, unused reset token. */
export function resetPassword(
  input: ResetPasswordInput
): Promise<MutationResult<void>> {
  return sendResultMutation('POST', '/api/auth/password/reset', input);
}
