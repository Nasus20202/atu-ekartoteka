import {
  type AnyRoute,
  createRouter,
  type RouterHistory,
} from '@tanstack/react-router';

import { getQueryClient } from '@/platform/api/query-client';
import {
  parseSearchParams,
  stringifySearchParams,
} from '@/platform/router/location';
import { passUpError } from '@/platform/router/route-boundary';

/**
 * The router of a route tree. Intent preloading starts a route's loaders and
 * chunk when a link is hovered or focused; the loaders read through the query
 * cache, so a preload of cached data costs nothing (TanStack Query owns
 * caching, hence no router-level stale time).
 */
export function createRouterOf<TRouteTree extends AnyRoute>(
  routeTree: TRouteTree,
  history?: RouterHistory
) {
  return createRouter({
    routeTree,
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
