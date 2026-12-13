import {
  type AnyRouter,
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router';
import { act, render, type RenderResult } from '@testing-library/react';
import type { ReactNode } from 'react';

import {
  parseSearchParams,
  stringifySearchParams,
} from '@/platform/router/location';
import {
  boundaryOf,
  type RouteBoundaryPages,
} from '@/platform/router/route-boundary';

export interface RoutedOptions {
  /** The pattern of `ui` (`/items/:id`); `ui` is shown at it */
  path?: string;
  /** The address the router starts at, when it is not `path` itself */
  address?: string;
  /** Other pages, by pattern (`/items/:id`), shown at their own addresses */
  routes?: Record<string, ReactNode>;
  /** The not-found and error pages of the page at `path`, as a segment has them */
  boundary?: RouteBoundaryPages;
}

/** A route pattern of this app (`/items/:id`) as TanStack Router writes it (`/items/$id`). */
const toRouterPath = (pattern: string) =>
  pattern.replace(/:([A-Za-z]+)/g, '$$$1');

/**
 * Renders UI inside a memory router, as the app renders its pages: `ui` is
 * the page at `path`, `routes` the other pages. The first load is awaited, so
 * the page is on screen when the promise resolves.
 */
export async function renderRouted(
  ui: ReactNode,
  { path = '/', address = path, routes = {}, boundary = {} }: RoutedOptions = {}
): Promise<RenderResult & { router: AnyRouter }> {
  const root = createRootRoute({ component: Outlet });
  const pages = { [path]: ui, ...routes };
  const children = Object.entries(pages).map(([pattern, element]) =>
    createRoute({
      getParentRoute: () => root,
      path: toRouterPath(pattern),
      component: () => element,
      // The boundary belongs to the page at `path`, as a segment's does
      ...(pattern === path ? boundaryOf(boundary) : {}),
    })
  );
  const router = createRouter({
    routeTree: root.addChildren(children),
    history: createMemoryHistory({ initialEntries: [address] }),
    parseSearch: parseSearchParams,
    stringifySearch: stringifySearchParams,
  });

  let result!: RenderResult;
  await act(async () => {
    result = render(<RouterProvider router={router} />);
    await router.load();
  });

  return Object.assign(result, { router: router as AnyRouter });
}

/**
 * Runs a hook inside a router at `path`: `result.current` is the hook's latest
 * return value, and `router` navigates the test.
 */
export async function renderRoutedHook<T>(
  useHook: () => T,
  options: RoutedOptions = {}
) {
  const result: { current: T } = { current: undefined as T };
  function HookProbe() {
    result.current = useHook();
    return null;
  }
  const view = await renderRouted(<HookProbe />, options);
  return Object.assign(view, { result });
}
