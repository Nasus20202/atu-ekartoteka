import type { Request, Response } from '@playwright/test';

/** Header the SPA sends on every request that replaced a Server Action. */
export const ACTION_HEADER = 'x-ekartoteka-action';

/**
 * A mutation that used to be a Server Action and came back from the server: a
 * same-origin API mutation carrying the action header. A Server Action
 * answered 200 for a refused, invalid or failed call too, with the reason in
 * the body, so every status counts here; the caller asserts what the page
 * shows next.
 *
 * Firefox does not surface the custom header through Playwright's request
 * introspection, so a same-origin non-GET request counts as well; reads in
 * these flows are GETs and never match.
 */
export function isServerActionResponse(response: Response): boolean {
  const request = response.request();

  return (
    (request.headers()[ACTION_HEADER] !== undefined ||
      request.method() !== 'GET') &&
    isSameOriginAsPage(request)
  );
}

function isSameOriginAsPage(request: Request): boolean {
  try {
    return (
      new URL(request.url()).origin === new URL(request.frame().url()).origin
    );
  } catch {
    // frame() throws for requests that no page started (service workers)
    return false;
  }
}
