import type { MutationResult } from '@/mutations/mutation-result';
import { sendResultMutation } from '@/platform/api/mutation';

interface ForgotPasswordInput {
  email: string;
  turnstileToken: string | null;
}

/** Emails a reset link when the account exists; succeeds either way. */
export function forgotPassword(
  input: ForgotPasswordInput
): Promise<MutationResult<void>> {
  return sendResultMutation('POST', '/api/auth/password/forgot', input);
}
