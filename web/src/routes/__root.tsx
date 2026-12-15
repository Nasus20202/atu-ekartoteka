import { createRootRouteWithContext } from '@tanstack/react-router';

import GlobalError from '@/pages/global-error';
import RootLayout from '@/pages/layout';
import NotFound from '@/pages/not-found';
import type { RouterContext } from '@/platform/router/context';
import {
  type RouteErrorProps,
  toError,
} from '@/platform/router/route-boundary';
import { RouterBusy } from '@/platform/router/router-busy';

/**
 * The root of the route tree: the providers every page renders in, and the
 * last-resort error page, which is outside those providers.
 */
export const Route = createRootRouteWithContext<RouterContext>()({
  component: RootWithBusy,
  notFoundComponent: NotFound,
  errorComponent: function RootError({ error, reset }: RouteErrorProps) {
    return <GlobalError error={toError(error)} reset={reset} />;
  },
});

function RootWithBusy() {
  return (
    <>
      <RootLayout />
      <RouterBusy />
    </>
  );
}
