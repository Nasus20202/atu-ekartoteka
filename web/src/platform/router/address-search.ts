import { useRouter } from '@tanstack/react-router';
import { useCallback, useSyncExternalStore } from 'react';

/**
 * The query of the address as the page holds it, including the changes written
 * through the history API that bypass the router. A router navigation reruns
 * the guards and the loaders and reloads the page; a filter, a sort or a chosen
 * tab only updates the address and the reads that depend on it.
 *
 * A write wins over the router's location only while that location holds: any
 * move of the location — a navigation, a browser back — drops the write, and
 * the address is re-read as it is.
 */

type Listener = () => void;

type Router = NonNullable<ReturnType<typeof useRouter>>;

const listeners = new Set<Listener>();

/** The router the subscribers read the location from, when there is one. */
let activeRouter: Router | null = null;

/** The last write: the location it was based on and the address it produced. */
let written: { base: string; href: string } | null = null;

/** The query of a path + query address, with its leading `?`. */
function queryOf(href: string): string {
  const queryAt = href.indexOf('?');
  return queryAt === -1 ? '' : href.slice(queryAt);
}

/** The path and query of the location the router or the address bar holds. */
function readBase(router: Router | null): string {
  if (router) {
    const location = router.history.location;
    return location.pathname + location.search;
  }
  return typeof window === 'undefined'
    ? ''
    : window.location.pathname + window.location.search;
}

/** A write whose base location no longer holds steps aside. */
function revalidate() {
  if (written && written.base !== readBase(activeRouter)) {
    written = null;
  }
}

function notify() {
  revalidate();
  listeners.forEach((listener) => listener());
}

/**
 * Drops the written address. For tests that move the address bar without a
 * notification, which no reader of the page would do.
 *
 * @lintignore
 */
export function resetAddressSearch(): void {
  written = null;
}

/**
 * The location the address writes are based on (path + query). Re-renders on a
 * router navigation, on a write and on a browser navigation (back, forward);
 * outside a router it follows the address bar.
 */
export function useAddressBase(): string {
  const router = useRouter({ warn: false });
  const subscribe = useCallback(
    (listener: Listener) => {
      activeRouter = router ?? null;
      const wrapped = () => {
        revalidate();
        listener();
      };
      listeners.add(wrapped);
      window.addEventListener('popstate', wrapped);
      const unsubscribe = router?.history.subscribe(wrapped);
      return () => {
        listeners.delete(wrapped);
        window.removeEventListener('popstate', wrapped);
        unsubscribe?.();
      };
    },
    [router]
  );
  return useSyncExternalStore(
    subscribe,
    () => readBase(router),
    () => ''
  );
}

/**
 * The live query of the address, with its leading `?`: the location's own, or
 * the query of the last write while its base location still holds.
 */
export function useSearchString(): string {
  const base = useAddressBase();
  const override = useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    () => (written?.base === base ? queryOf(written.href) : null),
    () => null
  );
  return override ?? queryOf(base);
}

/**
 * Merges values into the query of the address — an empty or null value removes
 * its parameter, the others stay — and writes the address through the history
 * API, keeping the history entry's state, so the router stays on the same
 * location. No router navigation runs: the readers of the address take the
 * live query through `useSearchString`.
 */
export function writeAddressSearch(
  values: Record<string, string | null>,
  base: string
): void {
  const current = written?.base === base ? written.href : base;
  const queryAt = current.indexOf('?');
  const pathname = queryAt === -1 ? current : current.slice(0, queryAt);
  const params = new URLSearchParams(
    queryAt === -1 ? '' : current.slice(queryAt)
  );
  for (const [name, value] of Object.entries(values)) {
    if (value) params.set(name, value);
    else params.delete(name);
  }
  const query = params.toString();
  const href = query ? `${pathname}?${query}` : pathname;
  written = { base, href };
  if (typeof window !== 'undefined') {
    // The address bar follows the write; the router's own location does not
    window.history.replaceState(window.history.state, '', href);
  }
  notify();
}
