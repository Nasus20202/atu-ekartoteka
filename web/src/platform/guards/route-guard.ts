import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import { isApprovedAdmin } from '@/lib/auth/rules/admin-access';
import { isProtectedPath, loginPathFor } from '@/lib/auth/rules/callback-url';
import { DASHBOARD_PATH, homePathFor } from '@/lib/auth/rules/home-path';
import type { AccountMe } from '@/lib/auth/types/account-me';
import { readSession } from '@/platform/guards/read-session';
import { ensureAccount } from '@/platform/guards/use-account';
import type { RouterContext } from '@/platform/router/context';
import { redirectTo } from '@/platform/router/redirect';
import {
  findRouteByPattern,
  type RouteGuardName,
  type RoutePattern,
} from '@/platform/title/routes';

const LOGIN_PATH = '/login';
const PUBLIC_GUARD: RouteGuardName = 'public';

/** Guards decided by the session alone; the others read the account as well. */
const SESSION_ONLY_GUARDS: RouteGuardName[] = ['user'];

/**
 * Where a guard that reads the account sends the visitor it refuses, or
 * undefined to let them in. Every guard name is handled, so a guard that
 * routes.json adds fails the type check until it has a rule here.
 */
function accountRefusal(
  guard: RouteGuardName,
  account: AccountMe | null
): string | undefined {
  switch (guard) {
    case 'root':
      return homePathFor(account);
    case 'admin':
      return isApprovedAdmin(account) ? undefined : DASHBOARD_PATH;
    case 'approvedTenant':
      return isApprovedAccount(account) ? undefined : DASHBOARD_PATH;
    case 'public':
    case 'user':
      return undefined;
    default:
      return assertNever(guard);
  }
}

function assertNever(value: never): never {
  throw new Error(`Unhandled route guard: ${String(value)}`);
}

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
    const refusal = accountRefusal(guard, account);
    if (refusal) throw redirectTo(refusal);
  }

  if (redirectTarget) throw redirectTo(redirectTarget);
}

/**
 * The `beforeLoad` of a page, from its entry in `@routes`; undefined for a
 * public page, which needs no check.
 */
export function guardFor(pattern: RoutePattern) {
  const route = findRouteByPattern(pattern);
  const guard = route?.guard ?? PUBLIC_GUARD;
  if (guard === PUBLIC_GUARD) return undefined;

  return (options: GuardOptions) => checkGuard(guard, route?.redirect, options);
}
