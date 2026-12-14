import type { AnyRoute } from '@tanstack/react-router';
import { describe, expect, it } from 'vitest';

import { ROUTES } from '@/platform/title/routes';
import { routeTree } from '@/routeTree.gen';

/**
 * The address of a route: its id is added to the address of its parent. The
 * pathless layouts (`_app`) and the route groups add nothing, so their ids
 * start with `_` and are skipped.
 */
function addressOf(parent: string, route: AnyRoute): string {
  const id = String((route.options as { id?: string }).id ?? '');
  const segments = id
    .split('/')
    .filter((part) => part !== '' && !part.startsWith('_'));
  const base = parent.replace(/\/$/, '');
  return (
    segments.reduce((address, segment) => `${address}/${segment}`, base) || '/'
  );
}

/** The address of a page as routes.json writes it: `/items/:id`. */
const toPattern = (address: string) => address.replace(/\$(\w+)/g, ':$1');

/** The pages of the file-based tree: the routes without child routes, except the catch-all of unknown addresses. */
function pagesOf(route: AnyRoute, parent = ''): string[] {
  const children = Object.values(route.children ?? {}) as AnyRoute[];
  return children.flatMap((child) => {
    const address = addressOf(parent, child);
    if (Object.keys(child.children ?? {}).length > 0)
      return pagesOf(child, address);
    return address === '/$' ? [] : [toPattern(address)];
  });
}

describe('route tree', () => {
  it('has exactly the pages of routes.json', () => {
    const pages = pagesOf(routeTree).sort();
    const patterns = ROUTES.map((route) => route.pattern).sort();

    expect(pages).toEqual(patterns);
  });
});
