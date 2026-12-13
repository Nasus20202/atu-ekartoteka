import {
  createRootRouteWithContext,
  createRouter,
  type NotFoundRouteComponent,
  Outlet,
  type RouteComponent,
  type RouterHistory,
} from '@tanstack/react-router';
import type { ComponentType } from 'react';

import { getQueryClient } from '@/platform/api/query-client';
import type { RouterContext } from '@/platform/router/context';
import {
  parseSearchParams,
  stringifySearchParams,
} from '@/platform/router/location';
import {
  type ErrorPageProps,
  passUpError,
  type RouteErrorProps,
  toError,
} from '@/platform/router/route-boundary';
import { RouterBusy } from '@/platform/router/router-busy';
import { type Segment, toRoute } from '@/platform/router/segment';

export interface SegmentRouterOptions {
  /** The pages below the root, as folders */
  tree: Segment;
  /** The root layout: the providers every page renders in */
  Root?: ComponentType;
  /** The last-resort error page of the root layout, outside its providers */
  RootError?: ComponentType<ErrorPageProps>;
  /** The page for an address no segment has */
  NotFound?: ComponentType;
  history?: RouterHistory;
}

/**
 * The router of a segment tree. Intent preloading starts a route's loaders and
 * chunk when a link is hovered or focused; the loaders read through the query
 * cache, so a preload of cached data costs nothing (TanStack Query owns
 * caching, hence no router-level stale time).
 */
export function createSegmentRouter({
  tree,
  Root = Outlet,
  RootError,
  NotFound,
  history,
}: SegmentRouterOptions) {
  const rootRoute = createRootRouteWithContext<RouterContext>()({
    component: function RootWithBusy() {
      return (
        <>
          <Root />
          <RouterBusy />
        </>
      );
    } as RouteComponent,
    notFoundComponent: NotFound as NotFoundRouteComponent | undefined,
    errorComponent: RootError
      ? ({ error, reset }: RouteErrorProps) => (
          <RootError error={toError(error)} reset={reset} />
        )
      : undefined,
  });

  return createRouter({
    routeTree: rootRoute.addChildren([toRoute(tree, rootRoute)]),
    history,
    context: { queryClient: getQueryClient() },
    defaultPreload: 'intent',
    defaultPreloadStaleTime: 0,
    scrollRestoration: true,
    parseSearch: parseSearchParams,
    stringifySearch: stringifySearchParams,
    defaultErrorComponent: passUpError,
  });
}
