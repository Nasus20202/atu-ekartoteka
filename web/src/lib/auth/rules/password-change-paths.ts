export const CHANGE_PASSWORD_PATH = '/change-password';

/**
 * Pages a user who must change the password may still open. Keep in sync with
 * `allowedPages` in `internal/platform/webshell/proxy.go`.
 */
const ALLOWED_PREFIXES: string[] = [CHANGE_PASSWORD_PATH, '/login', '/privacy'];

/** Matches a path segment prefix, so `/login-anything` does not pass. */
export function matchesPathPrefix(pathname: string, prefix: string): boolean {
  return pathname === prefix || pathname.startsWith(`${prefix}/`);
}

export function isAllowedPath(pathname: string): boolean {
  return ALLOWED_PREFIXES.some((prefix) => matchesPathPrefix(pathname, prefix));
}
