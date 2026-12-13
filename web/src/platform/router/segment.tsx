import type { ComponentType } from 'react';
import { Outlet, type RouteObject } from 'react-router';

import {
  createRouteBoundary,
  type ErrorPageProps,
} from '@/platform/router/route-boundary';

type Lazy<T> = () => Promise<{ default: T }>;

/** One folder of the old `src/app` tree. */
export interface Segment {
  /** Path of the folder; omitted for a route group such as `(auth)` */
  path?: string;
  /** `layout.tsx`: stays mounted while its pages change; renders `<Outlet />` */
  Layout?: ComponentType;
  /** `page.tsx`, loaded on demand */
  page?: Lazy<ComponentType>;
  /** `not-found.tsx` */
  NotFound?: ComponentType;
  /** `error.tsx` */
  ErrorPage?: ComponentType<ErrorPageProps>;
  /** Wraps the page (not the layout), e.g. the guard of the route */
  wrapPage?: (page: ComponentType, pattern: string) => ComponentType;
  children?: Segment[];
}

function joinPath(parent: string, path?: string): string {
  if (!path) return parent;
  return parent === '/' ? `/${path}` : `${parent}/${path}`;
}

/**
 * Page loaders by pattern, for intent prefetching: hovering or focusing a
 * link (or an explicit `router.prefetch`) starts loading its chunk while
 * the user is still deciding, so the navigation itself is instant. A
 * failed prefetch is swallowed — the real navigation retries and reports.
 */
const pageLoaders = new Map<string, Lazy<ComponentType>>();

function findPageLoader(pathname: string): Lazy<ComponentType> | undefined {
  const direct = pageLoaders.get(pathname);
  if (direct) return direct;
  const parts = pathname.split('/').filter(Boolean);
  for (const [pattern, load] of pageLoaders) {
    const expected = pattern.split('/').filter(Boolean);
    const catchAll = expected.at(-1)?.endsWith('...}');
    const lengthOk = catchAll
      ? parts.length >= expected.length - 1
      : parts.length === expected.length;
    const matches = expected.every((segment, index) => {
      if (segment.startsWith('{'))
        return catchAll || parts[index] !== undefined;
      return segment === parts[index];
    });
    if (matches && lengthOk) return load;
  }
  return undefined;
}

/** Starts loading the page chunk for `pathname`, if one is registered. */
export function prefetchPage(pathname: string): void {
  const load = findPageLoader(pathname);
  if (load) void load().catch(() => undefined);
}

/**
 * Turns a segment into routes with layout nesting: the layout wraps
 * the boundary, so a not-found or error page appears inside the layout of its
 * own segment, and the boundary wraps the page and the child segments.
 */
export function toRoute(segment: Segment, parentPattern = '/'): RouteObject {
  const pattern = joinPath(parentPattern, segment.path);
  const { page, wrapPage } = segment;
  if (page) pageLoaders.set(pattern, page);

  const pageRoute = page && {
    lazy: async () => {
      const Page = (await page()).default;
      return { Component: wrapPage ? wrapPage(Page, pattern) : Page };
    },
  };
  const hasBoundary = Boolean(segment.NotFound || segment.ErrorPage);
  const children = segment.children ?? [];

  // A folder with a page alone is a leaf; a catch-all can only be one
  if (pageRoute && !segment.Layout && !hasBoundary && children.length === 0) {
    return { path: segment.path, ...pageRoute };
  }

  const inner: RouteObject[] = children.map((child) =>
    toRoute({ wrapPage, ...child }, pattern)
  );
  if (pageRoute) {
    inner.unshift({ index: true, ...pageRoute });
  }

  return {
    path: segment.path,
    Component: segment.Layout ?? Outlet,
    children: hasBoundary
      ? [
          {
            ErrorBoundary: createRouteBoundary({
              NotFound: segment.NotFound,
              ErrorPage: segment.ErrorPage,
            }),
            children: inner,
          },
        ]
      : inner,
  };
}

/** The patterns of every page under a segment, as `routes.json` lists them. */
export function pagePatterns(segment: Segment, parentPattern = '/'): string[] {
  const pattern = joinPath(parentPattern, segment.path);
  return [
    ...(segment.page ? [pattern] : []),
    ...(segment.children ?? []).flatMap((child) =>
      pagePatterns(child, pattern)
    ),
  ];
}
