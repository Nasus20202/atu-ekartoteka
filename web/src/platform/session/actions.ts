import {
  CALLBACK_URL_PARAM,
  DEFAULT_AFTER_LOGIN_PATH,
  safeCallbackPath,
} from '@/lib/auth/rules/callback-url';
import { GENERIC_ERROR_MESSAGE } from '@/lib/shared/utils/error-message';
import { browser } from '@/platform/session/browser';
import {
  announceSessionChange,
  GOOGLE_PATH,
  isSession,
  JSON_HEADERS,
  jsonBody,
  LOGIN_PATH,
  LOGOUT_PATH,
  requestSession,
} from '@/platform/session/client';
import { sessionStore } from '@/platform/session/store';
import type {
  Credentials,
  Session,
  SignInResult,
} from '@/platform/session/types';

const HTTP_UNAUTHORIZED = 401;
const INVALID_CREDENTIALS_MESSAGE = 'Nieprawidłowy email lub hasło';
const TOTP_REQUIRED_MESSAGE = 'Wprowadź kod z aplikacji uwierzytelniającej';

/** Signs in with email and password; the answer carries the session, so nothing is read again. */
export async function signIn(credentials: Credentials): Promise<SignInResult> {
  try {
    const response = await fetch(LOGIN_PATH, {
      method: 'POST',
      headers: JSON_HEADERS,
      body: jsonBody({ ...credentials }),
    });
    if (response.status === HTTP_UNAUTHORIZED) {
      const body: unknown = await response.json().catch(() => null);
      const code =
        typeof body === 'object' && body !== null && 'code' in body
          ? String((body as { code: unknown }).code)
          : '';
      if (code === 'totp-required') {
        return { ok: false, error: TOTP_REQUIRED_MESSAGE, totpRequired: true };
      }
      return { ok: false, error: INVALID_CREDENTIALS_MESSAGE };
    }
    const body: unknown = response.ok ? await response.json() : null;
    if (!isSession(body)) return { ok: false, error: GENERIC_ERROR_MESSAGE };
    sessionStore.set(body);
    announceSessionChange();
    return { ok: true };
  } catch (error) {
    console.error('Sign-in request failed', error);
    return { ok: false, error: GENERIC_ERROR_MESSAGE };
  }
}

/** Leaves for Google; the server sends the browser back to the page, which must be a path of this app. */
export function signInWithGoogle(callbackPath: string) {
  const target = safeCallbackPath(callbackPath) ?? DEFAULT_AFTER_LOGIN_PATH;
  browser.assign(
    `${GOOGLE_PATH}?${new URLSearchParams({ [CALLBACK_URL_PARAM]: target })}`
  );
}

/** Ends the session here and in the other tabs. */
export async function signOut(): Promise<void> {
  try {
    await fetch(LOGOUT_PATH, { method: 'POST' });
  } catch (error) {
    console.error('Sign-out request failed', error);
  }
  sessionStore.set(null);
  announceSessionChange();
}

/** Reads the session once more (after the server has set a new one, as a registration does). */
export async function reloadSession(): Promise<Session | null> {
  const session = await requestSession();
  announceSessionChange();
  return session;
}

/** Asks the server to read the account again and re-issue the session. */
export async function refreshSession(): Promise<Session | null> {
  const session = await requestSession('POST');
  announceSessionChange();
  return session;
}
