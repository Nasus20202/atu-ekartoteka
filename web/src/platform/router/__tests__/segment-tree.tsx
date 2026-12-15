import {
  type AnyRoute,
  createMemoryHistory,
  createRootRouteWithContext,
  createRoute,
  lazyRouteComponent,
  type NotFoundRouteComponent,
  Outlet,
  type RouteComponent,
  type RouterHistory,
  RouterProvider,
} from '@tanstack/react-router';
import { act, render, type RenderResult } from '@testing-library/react';
import { type ComponentType, type ReactNode } from 'react';

import { guardFor } from '@/platform/guards/route-guard';
import type { RouterContext } from '@/platform/router/context';
import { createRouterOf } from '@/platform/router/create-router';
import {
  boundaryOf,
  type RouteErrorProps,
  toError,
} from '@/platform/router/route-boundary';
import { RouterBusy } from '@/platform/router/router-busy';
import { useRouter } from '@/platform/router/use-router';
import type { RoutePattern } from '@/platform/title/routes';

/** The error page props the tests pass to a boundary. */
export interface ErrorPageProps {
  error: Error & { digest?: string };
  reset: () => void;
}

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
  // The pattern is built from the segments, so it is checked at runtime by the
  // tests that compare the tree with routes.json, not by the type system.
  const guard = page ? guardFor(pattern as RoutePattern) : undefined;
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

/** A router of a segment tree, for the tests: the same layouts, boundaries and loaders as the app's route tree. */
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

  return createRouterOf(
    rootRoute.addChildren([toRoute(tree, rootRoute)]),
    history
  );
}

/** A page that renders `Page`, loaded on demand as the app loads its pages. */
export const lazyPage =
  (Page: () => ReactNode) => async (): Promise<{ default: ComponentType }> => ({
    default: Page as ComponentType,
  });

/** The tree of a test: the pages under the root, with the segments of the app. */
export function treeWith(children: Segment[]): Segment {
  return { id: 'tree', children };
}

export interface RenderSegmentsOptions {
  /** The root layout, as the app's providers are */
  Root?: ComponentType;
  /** The page of an address no segment has */
  NotFound?: ComponentType;
}

/** Renders a segment tree at an address, once its first load has finished. */
export async function renderSegmentsAt(
  path: string,
  tree: Segment,
  { Root, NotFound = () => null }: RenderSegmentsOptions = {}
) {
  const router = createSegmentRouter({
    tree,
    Root,
    NotFound,
    history: createMemoryHistory({ initialEntries: [path] }),
  });
  let view!: RenderResult;
  await act(async () => {
    view = render(<RouterProvider router={router} />);
    await router.load();
  });
  return Object.assign(view, { router });
}

/** A root layout with a button that refreshes every read of the app. */
export function RefreshRoot() {
  const router = useRouter();
  return (
    <>
      <button onClick={() => router.refresh()}>refresh</button>
      <Outlet />
    </>
  );
}
