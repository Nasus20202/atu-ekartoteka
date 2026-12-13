import routes from '@routes';
import { matchPath } from 'react-router';

export type RouteGuardName =
  'public' | 'root' | 'user' | 'admin' | 'approvedTenant';

export interface RouteEntry {
  pattern: string;
  title?: string;
  guard?: RouteGuardName;
  /** A fixed target the route sends an allowed visitor to */
  redirect?: string;
  public?: { description: string };
}

/** The route table shared with the server (`internal/platform/webshell/routes.json`). */
export const ROUTES = routes as RouteEntry[];

export function findRouteByPattern(pattern: string): RouteEntry | undefined {
  return ROUTES.find((route) => route.pattern === pattern);
}

/** The entry whose pattern matches the path; undefined for an unknown address. */
export function findRoute(pathname: string): RouteEntry | undefined {
  return ROUTES.find((route) => matchPath(route.pattern, pathname) !== null);
}
