import type { ReactNode } from 'react';

import { isProtectedPath, loginPathFor } from '@/lib/auth/rules/callback-url';
import { DASHBOARD_PATH } from '@/lib/auth/rules/home-path';
import {
  CHANGE_PASSWORD_PATH,
  isAllowedPath,
  matchesPathPrefix,
} from '@/lib/auth/rules/password-change-paths';
import { Navigate, usePathname } from '@/platform/router';
import { useSearchParams } from '@/platform/router/hooks';
import { useSession } from '@/platform/session/session-provider';

/**
 * Repeats the session rules of the route guards while the app is open: a
 * session that ends in another tab sends a protected page to the login page,
 * and the forced password change applies to every page, as the proxy applied
 * it. The guards before each page decide the first navigation; this decides
 * the changes that happen while the page is on screen.
 */
export function SessionGate({ children }: { children: ReactNode }) {
  const { data: session, status } = useSession();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const query = searchParams.toString();

  if (status === 'unauthenticated' && isProtectedPath(pathname)) {
    return (
      <Navigate
        to={loginPathFor(query ? `${pathname}?${query}` : pathname)}
        replace
      />
    );
  }
  if (session?.user.mustChangePassword && !isAllowedPath(pathname)) {
    return <Navigate to={CHANGE_PASSWORD_PATH} replace />;
  }
  if (
    session?.user &&
    !session.user.mustChangePassword &&
    matchesPathPrefix(pathname, CHANGE_PASSWORD_PATH)
  ) {
    return <Navigate to={DASHBOARD_PATH} replace />;
  }

  return children;
}
