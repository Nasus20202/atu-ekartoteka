/** Name of the span that covers one page view; the route follows it. */
export const PAGE_SPAN_NAME = 'page';

/** Route patterns the server accepts in a page span name (it refuses others). */
const ROUTE_PATTERN = /^\/[A-Za-z0-9_$./-]{0,127}$/;

/**
 * `page /dashboard/charges/$year` from the route's full path (an index route
 * ends in a slash, which is dropped), or `page` for a path the server would
 * refuse.
 */
export function pageSpanName(fullPath: string | undefined): string {
  const route =
    fullPath && fullPath.length > 1 ? fullPath.replace(/\/$/, '') : fullPath;
  return route && ROUTE_PATTERN.test(route)
    ? `${PAGE_SPAN_NAME} ${route}`
    : PAGE_SPAN_NAME;
}
