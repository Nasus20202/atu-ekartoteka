import { BoundedStore } from '../bounded-store';
import { TURNSTILE_DUMMY_TOKEN, TURNSTILE_VALID_TOKEN } from '../constants';

export interface SiteverifyResult {
  success: boolean;
  'error-codes'?: string[];
}

/** One siteverify call. The token itself is never stored. */
export interface TurnstileCheck {
  timeMs: number;
  success: boolean;
  token: string;
}

const ACCEPTED_TOKENS = new Map([
  [TURNSTILE_VALID_TOKEN, 'E2E test token'],
  [TURNSTILE_DUMMY_TOKEN, "Cloudflare's dummy token"],
]);
const MISSING_TOKEN = 'No token';
const UNKNOWN_TOKEN = 'Unknown token';

export const checkStore = new BoundedStore<TurnstileCheck>();

export function verifyMockToken(token: string | null): SiteverifyResult {
  const accepted = ACCEPTED_TOKENS.get(token ?? '');
  const success = accepted !== undefined;
  checkStore.add({
    timeMs: Date.now(),
    success,
    token: accepted ?? (token ? UNKNOWN_TOKEN : MISSING_TOKEN),
  });
  return success
    ? { success }
    : { success, 'error-codes': ['invalid-input-response'] };
}
