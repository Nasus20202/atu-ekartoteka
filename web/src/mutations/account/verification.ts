import type { MutationResult } from '@/mutations/mutation-result';
import { sendMutation } from '@/platform/api/mutation';

/** Emails a new verification link, at most once per five minutes. */
export function resendVerification(): Promise<
  MutationResult<{ message: string }>
> {
  return sendMutation('POST', '/api/account/verification');
}
