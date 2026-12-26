import { useParams as useRouteParams } from '@tanstack/react-router';
import { useMemo } from 'react';

import {
  useAddressBase,
  useSearchString,
} from '@/platform/router/address-search';

/** The path of the current address, without the query. */
export function usePathname(): string {
  const base = useAddressBase();
  const queryAt = base.indexOf('?');
  return queryAt === -1 ? base : base.slice(0, queryAt);
}

/**
 * The query of the current address; read-only, change it through
 * `useSearchParamsUpdate`. The value is the live address: a router navigation
 * re-renders through the location, a write through the history API notifies
 * the address store, and both read the same query.
 */
export function useSearchParams(): URLSearchParams {
  const search = useSearchString();
  return useMemo(() => new URLSearchParams(search), [search]);
}

/** The dynamic segments of the matched routes, e.g. `{ apartmentId }`. */
export function useParams<
  T extends Record<string, string> = Record<string, string>,
>(): T {
  return useRouteParams({ strict: false }) as T;
}
