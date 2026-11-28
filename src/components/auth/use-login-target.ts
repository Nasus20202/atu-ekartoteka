'use client';

import { useSearchParams } from 'next/navigation';

import {
  CALLBACK_URL_PARAM,
  DEFAULT_AFTER_LOGIN_PATH,
  safeCallbackPath,
} from '@/lib/auth/rules/callback-url';

/** Where to go after signing in: the page that asked for it, if any. */
export function useLoginTarget() {
  const requested = safeCallbackPath(useSearchParams().get(CALLBACK_URL_PARAM));

  return {
    /** The requested page, or null when the user opened the login page directly */
    requested,
    target: requested ?? DEFAULT_AFTER_LOGIN_PATH,
  } as const;
}
