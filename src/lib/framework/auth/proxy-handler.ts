import { NextRequest, NextResponse } from 'next/server';
import type { Session } from 'next-auth';

import {
  CALLBACK_URL_PARAM,
  isProtectedPath,
} from '@/lib/auth/rules/callback-url';

const CHANGE_PASSWORD_PATH = '/change-password';
const DASHBOARD_PATH = '/dashboard';
const LOGIN_PATH = '/login';
const PAGE_METHODS = ['GET', 'HEAD'];

const ALLOWED_PREFIXES: string[] = [
  CHANGE_PASSWORD_PATH,
  '/api/auth',
  '/_next',
  '/favicon.ico',
  '/login',
  '/logout',
  '/privacy',
];

/** Matches a path segment prefix, so `/login-anything` does not pass. */
function matchesPrefix(pathname: string, prefix: string): boolean {
  return pathname === prefix || pathname.startsWith(`${prefix}/`);
}

export function isAllowedPath(pathname: string): boolean {
  return ALLOWED_PREFIXES.some((prefix) => matchesPrefix(pathname, prefix));
}

export function handleMustChangePassword(
  request: NextRequest & { auth: Session | null }
): NextResponse | null {
  const { pathname } = request.nextUrl;
  const session = request.auth;

  if (session?.user?.mustChangePassword && !isAllowedPath(pathname)) {
    const url = request.nextUrl.clone();
    url.pathname = CHANGE_PASSWORD_PATH;
    return NextResponse.redirect(url);
  }

  if (
    session?.user &&
    !session.user.mustChangePassword &&
    matchesPrefix(pathname, CHANGE_PASSWORD_PATH)
  ) {
    const url = request.nextUrl.clone();
    url.pathname = DASHBOARD_PATH;
    return NextResponse.redirect(url);
  }

  return null;
}

/**
 * Sends an anonymous visitor of a protected page to the login page, which
 * opens the requested path (with its query) after the sign-in. Only page reads
 * are redirected: a Server Action post answers with its own denial.
 */
export function handleUnauthenticated(
  request: NextRequest & { auth: Session | null }
): NextResponse | null {
  const { pathname, search } = request.nextUrl;

  if (
    request.auth?.user ||
    !PAGE_METHODS.includes(request.method) ||
    !isProtectedPath(pathname)
  ) {
    return null;
  }

  const url = request.nextUrl.clone();
  url.pathname = LOGIN_PATH;
  url.search = '';
  url.searchParams.set(CALLBACK_URL_PARAM, `${pathname}${search}`);

  return NextResponse.redirect(url);
}
