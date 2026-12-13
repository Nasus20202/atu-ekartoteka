import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import { isApprovedAdmin } from '@/lib/auth/rules/admin-access';
import { isProtectedPath, loginPathFor } from '@/lib/auth/rules/callback-url';
import { DASHBOARD_PATH, homePathFor } from '@/lib/auth/rules/home-path';
import { readSession } from '@/platform/guards/read-session';
import { ensureAccount } from '@/platform/guards/use-account';
import type { RouterContext } from '@/platform/router/context';
import { redirectTo } from '@/platform/router/redirect';
import {
  findRouteByPattern,
  type RouteGuardName,
} from '@/platform/title/routes';

const LOGIN_PATH = '/login';
const PUBLIC_GUARD: RouteGuardName = 'public';

/** Guards decided by the session alone; the others read the account as well. */
const SESSION_ONLY_GUARDS: RouteGuardName[] = ['user'];

export interface GuardOptions {
  context: RouterContext;
  location: { pathname: string; searchStr: string };
}

/**
 * Repeats on a page navigation what the server does for a page request
 * (design Decision 7), before the page renders. It decides nothing about data:
 * every API call is checked by the server.
 */
async function checkGuard(
  guard: RouteGuardName,
  redirectTarget: string | undefined,
  { context, location }: GuardOptions
): Promise<void> {
  const session = await readSession();
  if (!session) {
    // As the proxy did: only the protected areas remember where the visitor was going
    const { pathname, searchStr } = location;
    throw redirectTo(
      isProtectedPath(pathname)
        ? loginPathFor(`${pathname}${searchStr}`)
        : LOGIN_PATH
    );
  }

  if (!SESSION_ONLY_GUARDS.includes(guard)) {
    const account = await ensureAccount(context.queryClient);
    if (guard === 'root') throw redirectTo(homePathFor(account));
    if (guard === 'admin' && !isApprovedAdmin(account)) {
      throw redirectTo(DASHBOARD_PATH);
    }
    if (guard === 'approvedTenant' && !isApprovedAccount(account)) {
      throw redirectTo(DASHBOARD_PATH);
    }
  }

  if (redirectTarget) throw redirectTo(redirectTarget);
}

/**
 * The `beforeLoad` of a page, from its entry in `@routes`; undefined for a
 * public page, which needs no check.
 */
export function guardFor(pattern: string) {
  const route = findRouteByPattern(pattern);
  const guard = route?.guard ?? PUBLIC_GUARD;
  if (guard === PUBLIC_GUARD) return undefined;

  return (options: GuardOptions) => checkGuard(guard, route?.redirect, options);
}
