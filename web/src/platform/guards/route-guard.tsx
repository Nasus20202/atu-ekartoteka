import type { ComponentType, ReactNode } from 'react';
import { Navigate, useLocation } from 'react-router';

import { isApprovedAccount } from '@/lib/auth/rules/account-access';
import { isApprovedAdmin } from '@/lib/auth/rules/admin-access';
import { isProtectedPath, loginPathFor } from '@/lib/auth/rules/callback-url';
import { DASHBOARD_PATH, homePathFor } from '@/lib/auth/rules/home-path';
import { AppBusy } from '@/platform/app/app-busy';
import { useAccount } from '@/platform/guards/use-account';
import { useSession } from '@/platform/session/session-provider';
import {
  findRouteByPattern,
  type RouteGuardName,
} from '@/platform/title/routes';

const LOGIN_PATH = '/login';
const PUBLIC_GUARD: RouteGuardName = 'public';

/** Guards decided by the session alone; the others read the account as well. */
const SESSION_ONLY_GUARDS: RouteGuardName[] = ['user'];

interface RouteGuardProps {
  guard: RouteGuardName;
  /** Fixed target for a visitor the guard lets in */
  redirect?: string;
  children: ReactNode;
}

const go = (to: string) => <Navigate to={to} replace />;

/**
 * Repeats on a client navigation what the server does for a page request
 * (design Decision 7). It decides nothing about data: every API call is
 * checked by the server. Until the answer is known nothing of the page is
 * rendered, only the marker that says the page is not there yet.
 */
function RouteGuard({ guard, redirect, children }: RouteGuardProps) {
  const { status, data: session } = useSession();
  const { pathname, search } = useLocation();
  const needsAccount = !SESSION_ONLY_GUARDS.includes(guard);
  const { account, error } = useAccount(
    needsAccount && status === 'authenticated'
  );

  if (status === 'loading') return <AppBusy reason="session" />;

  if (status === 'unauthenticated' || !session) {
    // As the proxy did: only the protected areas remember where the visitor was going
    return go(
      isProtectedPath(pathname)
        ? loginPathFor(`${pathname}${search}`)
        : LOGIN_PATH
    );
  }

  if (needsAccount) {
    if (error) throw error;
    if (account === undefined) return <AppBusy reason="guard" />;

    if (guard === 'root') {
      return go(homePathFor(account));
    }
    if (guard === 'admin' && !isApprovedAdmin(account)) {
      return go(DASHBOARD_PATH);
    }
    if (guard === 'approvedTenant' && !isApprovedAccount(account)) {
      return go(DASHBOARD_PATH);
    }
  }

  return redirect ? go(redirect) : children;
}

/** Wraps a page in the guard its pattern has in `@routes`. */
export function withRouteGuard(
  Page: ComponentType,
  pattern: string
): ComponentType {
  const route = findRouteByPattern(pattern);
  const guard = route?.guard ?? PUBLIC_GUARD;
  if (guard === PUBLIC_GUARD) return Page;

  return function GuardedPage() {
    return (
      <RouteGuard guard={guard} redirect={route?.redirect}>
        <Page />
      </RouteGuard>
    );
  };
}
