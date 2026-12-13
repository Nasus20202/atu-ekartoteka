import { isLocalPath } from '@/lib/shared/local-path';

export const DEFAULT_AFTER_LOGIN_PATH = '/dashboard';
export const CALLBACK_URL_PARAM = 'callbackUrl';

const LOGIN_PATH = '/login';
/** Pages that need a session; anyone else is sent to the login page first. */
const PROTECTED_PATH_PREFIXES = ['/dashboard', '/admin'] as const;
/** Only a path of this app is a valid target, never another origin. */
const PLACEHOLDER_ORIGIN = 'http://callback.invalid';
const EXCLUDED_TARGET_PREFIXES = [LOGIN_PATH, '/api', '/logout'];

function matchesPrefix(pathname: string, prefix: string): boolean {
  return pathname === prefix || pathname.startsWith(`${prefix}/`);
}

export function isProtectedPath(pathname: string): boolean {
  return PROTECTED_PATH_PREFIXES.some((prefix) =>
    matchesPrefix(pathname, prefix)
  );
}

/**
 * The path to open after signing in, or null when the value is missing or
 * unsafe: another origin, a protocol-relative or backslash trick, control
 * characters, or a page that would only send the user back to the login.
 * The normalised result is checked against the same rules as the input,
 * because removing dot segments can turn `/.//host` into the
 * protocol-relative `//host`.
 */
export function safeCallbackPath(value: string | null | undefined) {
  if (!value || !isLocalPath(value)) return null;

  let url: URL;
  try {
    url = new URL(value, PLACEHOLDER_ORIGIN);
  } catch {
    return null;
  }
  if (url.origin !== PLACEHOLDER_ORIGIN) return null;

  const result = `${url.pathname}${url.search}`;
  if (!isLocalPath(result)) return null;
  if (
    EXCLUDED_TARGET_PREFIXES.some((prefix) =>
      matchesPrefix(url.pathname, prefix)
    )
  ) {
    return null;
  }

  return result;
}

/** The login page that returns to `path` (with its query) after signing in. */
export function loginPathFor(path: string): string {
  return `${LOGIN_PATH}?${new URLSearchParams({ [CALLBACK_URL_PARAM]: path })}`;
}
