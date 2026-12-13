import { Outlet, useRouter } from '@tanstack/react-router';
import { useEffect } from 'react';

import { setUnauthorizedHandler } from '@/platform/api/unauthorized';
import { SessionGate } from '@/platform/guards/session-gate';
import { createUnauthorizedHandler } from '@/platform/guards/unauthorized-handler';
import { toLocation } from '@/platform/router/location';
import { useRouteTitle } from '@/platform/title/use-document-title';

/**
 * What every page shares below the root providers: the document title, the
 * forced password change and the sign-in check while the app is open, and the
 * reaction to a read the server refused.
 */
export function AppFrame() {
  const router = useRouter();
  useRouteTitle();

  useEffect(() => {
    setUnauthorizedHandler(
      createUnauthorizedHandler(async (path, options) => {
        await router.navigate({
          ...toLocation(path),
          replace: options.replace,
        });
      })
    );
    return () => setUnauthorizedHandler(null);
  }, [router]);

  return (
    <SessionGate>
      <Outlet />
    </SessionGate>
  );
}
