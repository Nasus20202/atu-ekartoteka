import { createBrowserRouter, type RouteObject } from 'react-router';

import GlobalError from '@/pages/global-error';
import { APP_TREE } from '@/pages/routes';
import { createRouteBoundary } from '@/platform/router/route-boundary';
import { toRoute } from '@/platform/router/segment';

/** The application routes under the last-resort boundary of the root layout. */
function appRoutes(): RouteObject[] {
  return [
    {
      ErrorBoundary: createRouteBoundary({ ErrorPage: GlobalError }),
      children: [toRoute(APP_TREE)],
    },
  ];
}

export function createAppRouter() {
  return createBrowserRouter(appRoutes());
}
