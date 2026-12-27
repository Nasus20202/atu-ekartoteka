import routes from '@routes';

import type { RouteGuardName } from '@/platform/title/route-types.gen';

export type {
  RouteGuardName,
  RoutePattern,
} from '@/platform/title/route-types.gen';

export interface RouteEntry {
  pattern: string;
  title?: string;
  guard?: RouteGuardName;
  /** A fixed target the route sends an allowed visitor to */
  redirect?: string;
  public?: { description: string };
}

/**
 * The route table shared with the server (`internal/platform/webshell/routes.json`).
 *
 * @lintignore
 */
export const ROUTES = routes as RouteEntry[];

export function findRouteByPattern(pattern: string): RouteEntry | undefined {
  return ROUTES.find((route) => route.pattern === pattern);
}

const segmentsOf = (path: string) => path.split('/').filter(Boolean);

/** Whether a path has the shape of a pattern: `:name` matches one segment. */
function matchesPattern(pattern: string, pathname: string): boolean {
  const expected = segmentsOf(pattern);
  const actual = segmentsOf(pathname);
  return (
    expected.length === actual.length &&
    expected.every(
      (segment, index) => segment.startsWith(':') || segment === actual[index]
    )
  );
}

/** The entry whose pattern matches the path; undefined for an unknown address. */
export function findRoute(pathname: string): RouteEntry | undefined {
  return ROUTES.find((route) => matchesPattern(route.pattern, pathname));
}
