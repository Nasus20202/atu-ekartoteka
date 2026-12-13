import {
  type AnyRoute,
  createRoute,
  lazyRouteComponent,
  Outlet,
  type RouteComponent,
} from '@tanstack/react-router';
import type { ComponentType } from 'react';

import { guardFor } from '@/platform/guards/route-guard';
import type { RouterContext } from '@/platform/router/context';
import {
  boundaryOf,
  type ErrorPageProps,
} from '@/platform/router/route-boundary';

type Lazy<T> = () => Promise<{ default: T }>;

/** Warms the reads of a page through the query client before it renders. */
type RouteLoader = (options: { context: RouterContext }) => unknown;

/** One folder of the app: a path segment, a route group, or the pages above them. */
export interface Segment {
  /** Path of the folder; omitted for a route group such as `(auth)` */
  path?: string;
  /** Route id of a segment without a path; unique among its siblings */
  id?: string;
  /** `layout.tsx`: stays mounted while its pages change; renders `<Outlet />` */
  Layout?: ComponentType;
  /** `page.tsx`, loaded on demand */
  page?: Lazy<ComponentType>;
  /** `not-found.tsx` */
  NotFound?: ComponentType;
  /** `error.tsx` */
  ErrorPage?: ComponentType<ErrorPageProps>;
  /** `loader` of the page (or of the segment when it has no page) */
  loader?: RouteLoader;
  /** Parses the query of the address into the search the segment and its children read */
  validateSearch?: (search: Record<string, unknown>) => object;
  children?: Segment[];
}

function joinPath(parent: string, path?: string): string {
  if (!path) return parent;
  return parent === '/' ? `/${path}` : `${parent}/${path}`;
}

/** `:id` and `*` in the path of a segment, as TanStack Router writes them: `$id` and `$`. */
function toRouterPath(path: string): string {
  return path
    .split('/')
    .map((part) => {
      if (part === '*') return '$';
      return part.startsWith(':') ? `$${part.slice(1)}` : part;
    })
    .join('/');
}

/**
 * Turns a segment into a route of the tree, with the layout nesting of the
 * folders: a segment's layout stays mounted while its pages change, its
 * not-found and error pages render inside that layout, and a page of a
 * segment with children is its index route (the page is guarded by its
 * `@routes` entry).
 */
export function toRoute(
  segment: Segment,
  parent: AnyRoute,
  parentPattern = '/'
): AnyRoute {
  const pattern = joinPath(parentPattern, segment.path);
  // A pathless segment always declares its id (see `Segment.id`)
  const identity =
    segment.path === undefined
      ? { id: segment.id as string }
      : { path: toRouterPath(segment.path) };
  const children = segment.children ?? [];
  const boundary = boundaryOf(segment);
  const page = segment.page && lazyRouteComponent(segment.page);
  const guard = page ? guardFor(pattern) : undefined;
  const search = segment.validateSearch
    ? { validateSearch: segment.validateSearch }
    : {};
  const isLeaf =
    page &&
    !segment.Layout &&
    children.length === 0 &&
    Object.keys(boundary).length === 0;

  if (isLeaf) {
    return createRoute({
      getParentRoute: () => parent,
      ...identity,
      component: page,
      beforeLoad: guard,
      loader: segment.loader,
      ...search,
    });
  }

  const node = createRoute({
    getParentRoute: () => parent,
    ...identity,
    component: (segment.Layout ?? Outlet) as RouteComponent,
    ...boundary,
    ...search,
    loader: page ? undefined : segment.loader,
  });
  const pageRoute = page
    ? [
        createRoute({
          getParentRoute: () => node,
          path: '/',
          component: page,
          beforeLoad: guard,
          loader: segment.loader,
        }),
      ]
    : [];
  node.addChildren([
    ...pageRoute,
    ...children.map((child) => toRoute(child, node, pattern)),
  ]);
  return node;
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
