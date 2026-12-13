import type { ReactNode } from 'react';
import { Navigate, useLocation } from 'react-router';

import {
  CHANGE_PASSWORD_PATH,
  isAllowedPath,
  matchesPathPrefix,
} from '@/lib/auth/rules/password-change-paths';
import { useSession } from '@/platform/session/session-provider';

const DASHBOARD_PATH = '/dashboard';

/**
 * The forced password change, as the proxy applied it to every page: a user
 * who must change the password sees only the allowed pages, and the change
 * page is closed to a signed-in user who does not have to.
 */
export function PasswordChangeGate({ children }: { children: ReactNode }) {
  const { data: session } = useSession();
  const { pathname } = useLocation();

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
