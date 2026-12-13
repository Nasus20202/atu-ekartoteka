import { useEffect } from 'react';
import { Outlet, ScrollRestoration, useNavigate } from 'react-router';

import { setUnauthorizedHandler } from '@/platform/api/unauthorized';
import { PasswordChangeGate } from '@/platform/guards/password-change-gate';
import { createUnauthorizedHandler } from '@/platform/guards/unauthorized-handler';
import { useRouteTitle } from '@/platform/title/use-document-title';

/**
 * What every page shares below the root providers: the document title, the
 * scroll position per history entry, the forced password change and the
 * reaction to a read the server refused.
 */
export function AppFrame() {
  const navigate = useNavigate();
  useRouteTitle();

  useEffect(() => {
    setUnauthorizedHandler(
      createUnauthorizedHandler(async (path, options) => {
        await navigate(path, options);
      })
    );
    return () => setUnauthorizedHandler(null);
  }, [navigate]);

  return (
    <PasswordChangeGate>
      <ScrollRestoration />
      <Outlet />
    </PasswordChangeGate>
  );
}
