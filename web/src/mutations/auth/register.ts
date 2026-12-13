import type { MutationResult } from '@/mutations/mutation-result';
import { sendResultMutation } from '@/platform/api/mutation';

interface RegisterInput {
  email: string;
  password: string;
  name?: string;
  isFirstAdmin: boolean;
  turnstileToken: string | null;
}

interface RegisterData {
  requiresVerification: boolean;
}

/** Creates an account and signs it in: the answer sets the session cookie. */
export function register(
  input: RegisterInput
): Promise<MutationResult<RegisterData>> {
  return sendResultMutation('POST', '/api/auth/register', input);
}
